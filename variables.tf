variable "bucket_name" {
  type = string
  default = "ifpb-bucket-erick-ribeiro"
}

variable "ami_id" {
  type = string
  default = "ami-0b6c6ebed2801a5cb" #  us-east-1 - noble numbat - 24.04 LTS - amd64 - hvm:ebs-ssd-gp3
}
