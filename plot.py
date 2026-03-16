import numpy as np
import matplotlib.pyplot as plt

data = np.loadtxt("filtered_log", encoding="utf-16")

iterations = data[:, 0]
residuals = data[:, 1]

plt.figure()
plt.plot(iterations, residuals)
plt.yscale("log")

plt.xlabel("Iteration")
plt.ylabel("Residual")
plt.title("Convergence of Gauss-Seidel")

plt.grid(True)
plt.savefig("convergence.png", dpi=300)
plt.show()