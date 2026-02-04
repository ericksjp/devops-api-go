output "ec2_public_ip" {
  value = aws_instance.api.public_ip
}

output "bucket_name" {
  value = aws_s3_bucket.images.bucket
}
