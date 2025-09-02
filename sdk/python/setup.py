from setuptools import setup, find_packages

setup(
    name='titan',
    version='0.1.0',
    description='TitanPipe Python SDK',
    author='TitanPipe Contributors',
    packages=find_packages(),
    install_requires=[
        'requests',
        'numpy',
    ],
    entry_points={
        'console_scripts': [
            'titan-cli = titan.client:main',
        ],
    },
)
