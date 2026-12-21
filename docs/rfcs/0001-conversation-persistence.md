# RFC 0001: Multi-turn conversation persistence

Status: draft — decisions below are settled; open questions are not.

## Problem

`sendMessage` today is fully stateless: one user message in, one reply out,
nothing kept server-side. There's no way for a caller to have a real
back-and-forth conversation with context from earlier turns.

## Decisions

1. **Storage: MongoDB.** A conversation (one document, one array of
   messages) is the canonical document-store shape — no cross-table joins
   needed, and it scales horizontally by sharding on conversation/owner ID.
   Also a deliberate learning goal for this project.

2. **Package: `internal/conversation`.** Mirrors the existing
   `internal/billing` pattern: an interface (`Store`) in its own file
   (`store.go`), concrete Mongo implementation in a separate file (e.g.
   `mongo_store.go`). Lives under `internal/` like `billing`, `auth`,
   `anthropic` — not importable outside the module.

3. **Schema change:** `SendMessageInput` gets a new, **optional**
   `conversationId: ID` field. IDs are **server-generated**, not
   client-generated — omitting the field means "start a new conversation."

4. **Store interface shape:** separate `Create` and `Get` methods, not a
   combined `FindOrCreate`. Reasoning: the resolver already knows, directly
   from the GraphQL input, whether this is a new conversation (`nil` ID) or
   a continuing one (ID present) — that branch happens before the store is
   ever called, so the store doesn't need to re-derive it.

5. **Ownership check lives in the resolver, not the store ("Option B").**
   `Store.Get` fetches by ID only, with no awareness of who's asking.
   The resolver compares the returned `Conversation.OwnerID` (or whatever
   it ends up named) against the authenticated caller's identity itself.
   Explicit tradeoff accepted: this is "opt-in" safety — every future
   caller of `Get` must remember to do the check; nothing structurally
   forces it. Mitigation: a comment in the resolver flagging the check as
   load-bearing.

6. **Ownership-mismatch error is indistinguishable from not-found.**
   Whether a `conversationId` doesn't exist at all, or exists but belongs
   to a different customer, the resolver returns the same generic error
   either way — so a caller probing random IDs can't use the error to tell
   "doesn't exist" from "exists, not yours."

7. **No separate users/customers collection.** Identity already comes from
   the Auth0 JWT on every request (same claim already used for billing);
   the conversation document just stores that value directly as its owner
   field. No join table needed.

8. **Idempotency / retry safety is explicitly out of scope for v1.** A
   client retry of a timed-out `sendMessage` call could currently append a
   duplicate message and double-call Anthropic. Known limitation, deferred
   — not blocking the first version of this feature.

9. **Go convention:** `Store` methods return `(value, error)`, error last —
   not `(error, value)`.

## Resolved (2026-11-16, second pass)

- **A — Identity claim for ownership: `customClaims.StripeCustomerID`.**
  Already flows through every authenticated resolver today; no new
  plumbing needed. Would only diverge from Auth0's `sub` if one human had
  multiple billing identities, which sift doesn't support.
- **B — Message/Conversation field shape:**
  `Conversation{ ID, OwnerID, Messages []Message, CreatedAt }`,
  `Message{ Role string, Content string, CreatedAt time.Time }`. A new,
  separate type from `anthropic.Message` — `internal/conversation`
  shouldn't depend on `internal/anthropic`; the resolver translates
  between the two shapes. No per-message ID: nothing addresses an
  individual message directly in v1 (see history-fetch note below), so
  array position is a sufficient identifier for now.
- **History-fetch query is out of scope for v1.** Persistence exists so
  the *next* `sendMessage` call in the same session has context, not so a
  reloaded page can rehydrate history. If that changes later, revisit
  whether messages need their own IDs then.
- **C — Stale/invalid `conversationId`:** return an explicit error, not a
  silent fallback to a new conversation. Swapping conversations out from
  under the client without telling it is the more confusing failure mode.
- **D — Return shape:** add `conversationId` directly onto the `Message`
  GraphQL type for v1. Simplest option; revisit a dedicated payload type
  later only if `Message` needs to be reused somewhere conversation-
  agnostic.
- **E — Naming:** `AppendMessage` for the "add a message to an existing
  conversation" store method.
