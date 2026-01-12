import { CheckCircle2, Clock, Loader2, XCircle } from "lucide-react";

export default function Stats() {
  return (
    <div className="stats shadow w-full">
      <div className="stat">
        <div className="stat-figure text-success">
          <CheckCircle2 className="w-5 h-5" />
        </div>
        <div className="stat-title">成功</div>
        <div className="stat-value text-success">10</div>
      </div>

      <div className="stat">
        <div className="stat-figure text-error">
          <XCircle className="w-5 h-5" />
        </div>
        <div className="stat-title">失败</div>
        <div className="stat-value text-error">2</div>
      </div>

      <div className="stat">
        <div className="stat-figure text-warning">
          <Loader2 className="w-5 h-5 animate-spin" />
        </div>
        <div className="stat-title">运行</div>
        <div className="stat-value text-warning">1</div>
      </div>

      <div className="stat">
        <div className="stat-figure text-neutral">
          <Clock className="w-5 h-5" />
        </div>
        <div className="stat-title">等待中</div>
        <div className="stat-value">0</div>
      </div>

      <div className="stat">
        <div className="stat-value">86%</div>
        <div className="stat-title">平均成功率</div>
      </div>
    </div>
  );
}
