# 설계

1. 라우팅은 토큰을 전달받아 데이터 파싱을 하여 각 서비스 확인하여 라우팅 진행.

# MSA 서비스 목록

- Gateway Runtime

- Policy Engine
  정책 데이터 가공하여 처리하는 서버

- Policy Management
  DynamoDB/Postgres (버전/승인/배포 이력)

- Policy Distribution
  “배포된 최신 정책”을 런타임에 push/pull

- RateLimit Store
  Redis(Upstash/ElastiCache) 권장

- Logging/Analytics
  Kinesis/Firehose/S3 + Athena, 혹은 OpenSearch

- Domain Management
