# host and api_key can also come from CUBECLOUD_HOST and CUBECLOUD_API_KEY.
provider "cubecloud" {
  host    = "https://example.cubecloud.dev"
  api_key = var.cubecloud_api_key
}

variable "cubecloud_api_key" {
  type      = string
  sensitive = true
}
