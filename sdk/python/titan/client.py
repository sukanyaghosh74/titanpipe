import requests
from .dataset import Dataset

class Client:
    def __init__(self, catalog_url, sampler_url=None, shardmgr_url=None):
        self.catalog_url = catalog_url
        self.sampler_url = sampler_url
        self.shardmgr_url = shardmgr_url

    def open(self, name, version):
        # Fetch manifest from catalog
        resp = requests.get(f"{self.catalog_url}/api/v1/datasets/{name}/versions/{version}")
        manifest = resp.json() if resp.ok else {}
        return Dataset(name, version, manifest, self)
