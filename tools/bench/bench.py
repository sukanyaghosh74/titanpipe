import time
import numpy as np

def run_bench():
    # TODO: Connect to sampler, measure throughput/latency
    print("[STUB] Running bench...")
    times = [np.random.uniform(5, 15) for _ in range(100)]
    print(f"p50: {np.percentile(times, 50):.2f}ms, p95: {np.percentile(times, 95):.2f}ms")

if __name__ == "__main__":
    run_bench()
