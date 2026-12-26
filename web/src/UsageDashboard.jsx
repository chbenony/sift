function UsageDashboard({ usage }) {
  const totalTokens = usage ? usage.inputTokens + usage.outputTokens : 0;
  const inputShare = totalTokens ? usage.inputTokens / totalTokens : 0;
  const outputShare = totalTokens ? usage.outputTokens / totalTokens : 0;
  const inputPercent = totalTokens ? Math.round(inputShare * 100) : 0;
  const outputPercent = totalTokens ? 100 - inputPercent : 0;

  return (
    <div>
      <div className="flex gap-6 text-center">
        <div>
          <p className="text-gray-400 text-sm">Input tokens</p>
          <p className="text-white text-xl font-semibold">
            {usage.inputTokens.toLocaleString()}
          </p>
        </div>
        <div>
          <p className="text-gray-400 text-sm">Output tokens</p>
          <p className="text-white text-xl font-semibold">
            {usage.outputTokens.toLocaleString()}
          </p>
        </div>
        <div>
          <p className="text-gray-400 text-sm">Total tokens</p>
          <p className="text-white text-xl font-semibold">
            {totalTokens.toLocaleString()}
          </p>
        </div>
      </div>
      <div className="flex gap-[2px] h-7 mt-4">
        {inputShare > 0 && (
          <div
            className="bg-[#338ced] rounded flex items-center"
            style={{ width: `${inputShare * 100}%` }}
            tabIndex={0}
            title={`Input: ${usage.inputTokens.toLocaleString()} tokens (${inputPercent}%)`}
            aria-label={`Input tokens: ${usage.inputTokens.toLocaleString()}, ${inputPercent}% of total`}
          >
            {inputShare >= 0.15 && (
              <span className="text-[#0b0b0b] text-xs font-semibold pl-2">
                {inputPercent}%
              </span>
            )}
          </div>
        )}
        {outputShare > 0 && (
          <div
            className="bg-[#e76624] rounded flex items-center"
            style={{ width: `${outputShare * 100}%` }}
            tabIndex={0}
            title={`Output: ${usage.outputTokens.toLocaleString()} tokens (${outputPercent}%)`}
            aria-label={`Output tokens: ${usage.outputTokens.toLocaleString()}, ${outputPercent}% of total`}
          >
            {outputShare >= 0.15 && (
              <span className="text-[#0b0b0b] text-xs font-semibold pl-2">
                {outputPercent}%
              </span>
            )}
          </div>
        )}
      </div>
      <div className="flex gap-4 mt-2 text-xs text-gray-400">
        <span className="flex items-center gap-1">
          <span className="w-2 h-2 rounded-full bg-[#338ced]"></span>
          Input
        </span>
        <span className="flex items-center gap-1">
          <span className="w-2 h-2 rounded-full bg-[#e76624]"></span>
          Output
        </span>
      </div>
    </div>
  );
}

export default UsageDashboard;
