provider "aws" {
  region = "us-west-2"
}

resource "aws_s3_bucket" "titan_data" {
  bucket = "titan-data"
  acl    = "private"
}

# TODO: Add versioning, lifecycle, cross-region replication for production
