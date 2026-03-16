import numpy as np
import matplotlib.pyplot as plt
from mpl_toolkits.mplot3d import Axes3D

data = np.loadtxt("data1.csv", delimiter=",", encoding="utf-16")
Nx, Ny = data.shape
x = np.linspace(0, 1, Nx)
y = np.linspace(0, 1, Ny)
X, Y = np.meshgrid(x, y)

fig = plt.figure()
ax = fig.add_subplot(111, projection='3d')

surf = ax.plot_surface(X, Y, data, cmap='viridis')

ax.set_xlabel("X axis")
ax.set_ylabel("Y axis")
ax.set_zlabel("Z value")

plt.colorbar(surf)
plt.savefig("surface.png", dpi=300)
plt.show()