provider "aws" {
  region = "us-east-1"
}

# cria bucket s3
resource "aws_s3_bucket" "images" {
  bucket = var.bucket_name
}

// configura controle de propriedade do bucket
resource "aws_s3_bucket_ownership_controls" "images" {
  bucket = aws_s3_bucket.images.id
  rule {
    object_ownership = "BucketOwnerPreferred"
  }
}

// desabilita bloqueio de acesso público
resource "aws_s3_bucket_public_access_block" "images" {
  bucket = aws_s3_bucket.images.id
  block_public_acls   = false
  block_public_policy = false
}

// política de acesso público para o bucket
resource "aws_s3_bucket_policy" "public_read" {
  bucket = aws_s3_bucket.images.id

  policy = jsonencode({
    Version = "2012-10-17"
    Statement = [
      {
        Sid       = "PublicReadGetObject"
        Effect    = "Allow"
        Principal = "*"
        Action    = "s3:GetObject"
        Resource  = "${aws_s3_bucket.images.arn}/*"
      },
    ]
  })
  
  depends_on = [aws_s3_bucket_public_access_block.images]
}

# # --- sem permissão para criar recursos IAM ---
# # cria role IAM para EC2
# resource "aws_iam_role" "ec2_role" {
#   name = "go-s3-role"
#
#   assume_role_policy = jsonencode({
#     Version = "2012-10-17"
#     Statement = [{
#       Effect = "Allow"
#       Principal = {
#         Service = "ec2.amazonaws.com"
#       }
#       Action = "sts:AssumeRole"
#     }]
#   })
# }
#
# // anexa politica de acesso ao S3 na role criada
# resource "aws_iam_role_policy" "s3_policy" {
#   role = aws_iam_role.ec2_role.id
#
#   policy = jsonencode({
#     Version = "2012-10-17"
#     Statement = [{
#       Effect   = "Allow"
#       Action   = [
#         "s3:PutObject",
#         "s3:GetObject",
#         "s3:ListBucket"
#       ]
#       Resource = [
#         aws_s3_bucket.images.arn,
#         "${aws_s3_bucket.images.arn}/*"
#       ]
#     }]
#   })
# }
#
# # cria profile para a role
# resource "aws_iam_instance_profile" "ec2_profile" {
#   name = "go-s3-profile"
#   role = aws_iam_role.ec2_role.name
# }

# cria instancia EC2
resource "aws_instance" "api" {
  ami                    = var.ami_id
  instance_type          = "t3.micro"

  # iam_instance_profile   = aws_iam_instance_profile.ec2_profile.name
  key_name               = aws_key_pair.ssh_key.key_name
  vpc_security_group_ids = [
    aws_security_group.api_sg.id,
    aws_security_group.allow_ssh.id
  ]

  user_data = templatefile("${path.module}/user_data.sh", {})

  tags = {
    Name = "go-ec2-api-erick_ribeiro"
  }
}

// importa chave SSH existente para acesso à instância via 
resource "aws_key_pair" "ssh_key" {
  key_name   = "ssh-pkey"
  public_key = file("~/.ssh/id_ed25519.pub")
}

// permitir acesso SSH
resource "aws_security_group" "allow_ssh" {
  name        = "allow_ssh"
  description = "Allow SSH inbound traffic"

  ingress {
    from_port   = 22
    to_port     = 22
    protocol    = "tcp"
    cidr_blocks = ["0.0.0.0/0"]
  }
}

# permitir acesso na porta 80
resource "aws_security_group" "api_sg" {
  name = "go-api-sg"

  ingress {
    from_port   = 80
    to_port     = 80
    protocol    = "tcp"
    cidr_blocks = ["0.0.0.0/0"]
  }

  egress {
    from_port   = 0
    to_port     = 0
    protocol    = "-1"
    cidr_blocks = ["0.0.0.0/0"]
  }
}
