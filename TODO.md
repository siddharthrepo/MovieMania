# MovieMania Project - Todo List (Local-First Approach)

> Last Updated: January 11, 2026
> Approach: Build locally first (LocalStack, Minikube), then scale to cloud (AWS, EKS, Terraform)

---

## Phase 1: Backend Video Processing (Local Setup)

### 1. Design HLS streaming architecture
- [ ] Document HLS workflow locally (upload → FFmpeg → segments → playlist)
- [ ] Design local S3 (LocalStack) folder structure
  - [ ] `videos/{videoId}/original/`
  - [ ] `videos/{videoId}/hls/{quality}/`
  - [ ] `videos/{videoId}/master.m3u8`
- [ ] Plan status flow (uploaded → processing → ready → archived)
- [ ] Create/update database schema for HLS metadata in MongoDB
- [ ] Design API response structure for HLS playlist URLs

### 2. Integrate FFmpeg for video transcoding (Local)
- [ ] Install FFmpeg locally (test binary availability)
- [ ] Create FFmpeg wrapper service in Go (`/Server/MagicStreamMoviesServer/services/ffmpegService.go`)
  - [ ] Video validation and format detection
  - [ ] Command generation for multiple qualities (360p, 480p, 720p, 1080p)
  - [ ] Error handling and retry logic
  - [ ] Temporary file management
- [ ] Add FFmpeg Docker image to docker-compose
- [ ] Create test harness with sample videos
- [ ] Performance testing on different file sizes

### 3. Implement SQS queue for async video processing (LocalStack)
- [ ] Add AWS SQS SDK to Go dependencies
- [ ] Create SQS service in Go (`/Server/MagicStreamMoviesServer/services/sqsService.go`)
  - [ ] Message producer (sends job after upload confirmation)
  - [ ] Message consumer setup
  - [ ] Dead Letter Queue (DLQ) configuration
  - [ ] LocalStack SQS configuration in docker-compose
- [ ] Define message schema (VideoID, S3Key, UserID, Qualities, etc.)
- [ ] Implement retry logic and exponential backoff
- [ ] Add basic monitoring/logging for queue operations

### 4. Update ConfirmUpload to trigger SQS job
- [ ] Modify `videoService.ConfirmVideoUpload()` to:
  - [ ] Save metadata to MongoDB
  - [ ] Publish message to SQS queue
  - [ ] Set video status to "processing"
- [ ] Handle SQS publish errors gracefully
- [ ] Add logging for job creation

### 5. Build video processing worker service (Local)
- [ ] Create separate Go worker service (`/Server/VideoWorker`)
  - [ ] Main worker package structure
  - [ ] Configuration loading from env
  - [ ] Graceful shutdown handling
- [ ] Implement worker main loop:
  - [ ] Poll SQS for messages
  - [ ] Download video from S3 (LocalStack)
  - [ ] Run FFmpeg transcoding for multiple qualities
  - [ ] Upload HLS segments to S3 (LocalStack)
  - [ ] Update database status to "ready"
  - [ ] Delete temporary files
  - [ ] Handle message acknowledgment/deletion from SQS
- [ ] Add error handling and DLQ routing for failed jobs
- [ ] Create Docker image for worker service
- [ ] Add worker service to docker-compose
- [ ] Test end-to-end: upload → SQS → worker → HLS ready

### 6. Update GetStreamURL to return HLS playlist
- [ ] Modify `videoService.GetStreamURL()` to:
  - [ ] Check if video status is "ready"
  - [ ] Return master.m3u8 URL instead of direct file URL
  - [ ] Handle video not ready scenario
- [ ] Update frontend player to use HLS.js for adaptive bitrate
- [ ] Test with different player libraries (HLS.js, Video.js, etc.)

### 7. Add video metadata for quality/duration tracking
- [ ] Update VideoModel to include:
  - [ ] `HLSPlaylistURL`
  - [ ] `AvailableQualities` (array: 360p, 480p, 720p, 1080p)
  - [ ] `VideoDuration`
  - [ ] `ProcessingProgress` (0-100%)
  - [ ] `ProcessingStartedAt`
  - [ ] `ProcessingCompletedAt`
- [ ] Update database migration if needed
- [ ] Implement progress tracking during worker processing

### 8. Test backend video processing end-to-end
- [ ] Create test video files (small .mp4, .mkv, .webm)
- [ ] Upload video through API
- [ ] Verify SQS message creation
- [ ] Monitor worker processing
- [ ] Verify HLS segments in S3 (LocalStack)
- [ ] Stream video and test quality switching
- [ ] Test error scenarios (corrupt file, unsupported format, worker crash)

---

Phase 1 implementation bugs
1. add poster while upload
2. when movie uploaded add in queue and show on ui as queued and dont add in movies db till processing 
3. give option to update movie
4

## Phase 2: Movie Recommendation Service

### 9. Set up ChromaDB locally
- [ ] Add ChromaDB to docker-compose
  - [ ] Use chromadb/chroma:latest image
  - [ ] Expose port for local access
  - [ ] Persistent volume for embeddings
- [ ] Install Chroma Python client locally
- [ ] Test ChromaDB connectivity

### 10. Choose embedding model
- [ ] Evaluate embedding options:
  - [ ] Sentence Transformers (all-MiniLM-L6-v2) - lightweight
  - [ ] OpenAI embeddings - quality but costs
  - [ ] Local LLM embeddings (Ollama) - no external API
- [ ] Select model based on performance/cost/quality
- [ ] Create embedding generation utilities

### 11. Create Python recommendation service
- [ ] Create `/Server/RecommendationService` project structure
  - [ ] `app.py` (FastAPI main)
  - [ ] `services/` (recommendation logic)
  - [ ] `models/` (Pydantic models)
  - [ ] `utils/` (embedding, vectorization)
  - [ ] `requirements.txt`
  - [ ] `Dockerfile`
- [ ] Set up FastAPI with CORS
- [ ] MongoDB connection for movie data
- [ ] ChromaDB connection for embeddings

### 12. Implement recommendation algorithms
- [ ] Content-based recommendations:
  - [ ] Genre similarity
  - [ ] Cast/director similarity
  - [ ] Plot embeddings using embedding model
  - [ ] Tag/keyword similarity
- [ ] Collaborative filtering:
  - [ ] User ratings analysis
  - [ ] Watch history similarity
  - [ ] User-user similarity matrix
- [ ] Hybrid approach combining both methods
- [ ] Ranking and scoring system

### 13. Create recommendation API endpoints
- [ ] `GET /api/recommendations/:userId` - personalized recommendations
  - [ ] Based on watch history + ratings + genre preferences
  - [ ] Return top 10-20 movies
- [ ] `GET /api/similar-movies/:movieId` - content-based
  - [ ] Find similar movies using embeddings
  - [ ] Return top 10 similar titles
- [ ] `GET /api/trending` - trending movies
  - [ ] Based on view count + ratings
  - [ ] Weighted by recent views
- [ ] Error handling and fallback recommendations

### 14. Generate embeddings for existing movies
- [ ] Batch job to create embeddings for all movies:
  - [ ] Extract movie metadata (title, description, genre, etc.)
  - [ ] Generate embeddings using selected model
  - [ ] Store in ChromaDB with movieId as ID
  - [ ] Create indices for fast retrieval
- [ ] Test retrieval performance
- [ ] Set up periodic refresh job

### 15. Integrate recommendation service with main API
- [ ] Add recommendation service as HTTP dependency
- [ ] Expose recommendation endpoints through main API gateway
  - [ ] `/api/recommendations/:userId`
  - [ ] `/api/similar-movies/:movieId`
  - [ ] `/api/trending`
- [ ] Add caching layer (MongoDB cache or in-memory)
- [ ] Test integration end-to-end

### 16. Add recommendation service to docker-compose
- [ ] Create Python service entry
- [ ] Set environment variables
- [ ] Network configuration
- [ ] Test full stack: API → Recommendation Service → ChromaDB

### 17. Test recommendation engine
- [ ] Create test data with diverse genres/casts
- [ ] Test similarity search
- [ ] Test collaborative filtering
- [ ] Verify embedding quality
- [ ] Performance test on 1000+ movies
- [ ] Benchmark embedding generation time

---

## Phase 3: Kubernetes Orchestration (Local - Minikube)

### 18. Set up Minikube locally
- [ ] Install Minikube and kubectl
- [ ] Start Minikube cluster (`minikube start`)
- [ ] Configure docker context to use Minikube
- [ ] Verify cluster is running (`kubectl get nodes`)
- [ ] Install Minikube add-ons: dashboard, metrics-server

### 19. Create Kubernetes manifests for local services
- [ ] Create `/kubernetes` directory structure:
  - [ ] `namespaces/` 
  - [ ] `configmaps/`
  - [ ] `secrets/`
  - [ ] `services/`
  - [ ] `deployments/`
  - [ ] `volumes/`
- [ ] Create manifests for:
  - [ ] API server deployment
  - [ ] Video worker deployment
  - [ ] Recommendation service deployment
  - [ ] MongoDB StatefulSet
  - [ ] LocalStack service (or sidecar in pod)
  - [ ] ChromaDB deployment
- [ ] Configure service discovery between pods
- [ ] Set resource limits and requests

### 20. Deploy stack to Minikube
- [ ] Apply all K8s manifests
- [ ] Verify all pods are running (`kubectl get pods -A`)
- [ ] Check service endpoints (`kubectl get svc -A`)
- [ ] Test inter-pod communication
- [ ] Access services via Minikube tunnels/port-forward

### 21. Implement local development K8s workflow
- [ ] Configure hot-reload/development mode
- [ ] Skaffold setup for local development
  - [ ] Auto-build and deploy on code changes
  - [ ] Port forwarding configuration
- [ ] Helm charts for easier local deployment (optional)
- [ ] Documentation for local K8s workflow

### 22. Test complete stack on Minikube
- [ ] Upload video through API
- [ ] Verify worker processes job from SQS
- [ ] Check HLS segments in S3 (LocalStack)
- [ ] Get recommendations for test user
- [ ] Stream video with quality switching
- [ ] Monitor pods and logs: `kubectl logs -f <pod>`

---

## Phase 4: Cloud Infrastructure Setup (AWS)

### 23. Set up Terraform infrastructure as code
- [ ] Create Terraform directory structure (`/terraform`)
  - [ ] `main.tf` (provider, backend)
  - [ ] `vpc.tf` (VPC, subnets, security groups)
  - [ ] `iam.tf` (roles, policies)
  - [ ] `rds.tf` (PostgreSQL optional)
  - [ ] `elasticache.tf` (Redis for caching)
  - [ ] `s3.tf` (S3 buckets)
  - [ ] `sqs.tf` (SQS queues)
  - [ ] `eks.tf` (EKS cluster)
  - [ ] `ecr.tf` (ECR repositories)
  - [ ] `cloudfront.tf` (CDN for HLS)
  - [ ] `variables.tf`, `outputs.tf`
- [ ] Define AWS provider and backend state (S3 + DynamoDB)
- [ ] Create dev and prod environment configurations
- [ ] Test Terraform plan locally

### 24. Configure Ansible for deployment automation
- [ ] Create Ansible directory structure (`/ansible`)
  - [ ] `inventory/` (dev, staging, prod)
  - [ ] `group_vars/` (environment-specific vars)
  - [ ] `roles/` (reusable tasks)
  - [ ] `playbooks/`
- [ ] Create playbooks for:
  - [ ] EC2 instance provisioning
  - [ ] Dependencies installation (Docker, kubectl, aws-cli)
  - [ ] Application secret management
  - [ ] Configuration file deployment
  - [ ] SSL certificate installation
  - [ ] Log agent setup (CloudWatch)
- [ ] Test on staging environment

### 25. Deploy infrastructure with Terraform
- [ ] Initialize Terraform: `terraform init`
- [ ] Validate configuration: `terraform validate`
- [ ] Plan changes: `terraform plan -out=tfplan`
- [ ] Review and apply: `terraform apply tfplan`
- [ ] Verify all resources created in AWS console
- [ ] Document infrastructure outputs

### 26. Create AWS EKS cluster
- [ ] Use Terraform to provision EKS cluster
  - [ ] Define cluster version, node groups
  - [ ] Configure IAM roles
  - [ ] Enable logging and monitoring
- [ ] Configure kubectl for EKS: `aws eks update-kubeconfig`
- [ ] Verify cluster connectivity
- [ ] Install EKS add-ons (VPC CNI, CoreDNS, kube-proxy)

### 27. Migrate docker-compose services to EKS
- [ ] Adapt K8s manifests from Minikube for EKS
  - [ ] Update storage classes (use EBS)
  - [ ] Update ingress (use AWS ALB/NLB)
  - [ ] Configure RDS connection strings
  - [ ] Configure ElastiCache endpoints
- [ ] Push Docker images to ECR
- [ ] Deploy to EKS cluster
- [ ] Verify all services running and healthy

---

## Phase 5: CI/CD Pipeline Setup

### 28. Set up CI/CD pipeline for infrastructure (Terraform + GitHub Actions)
- [ ] Create `.github/workflows/terraform.yml`
  - [ ] Trigger: PR for plan, push to main for apply
  - [ ] Steps: validate → plan → comment on PR → apply
  - [ ] State locking with DynamoDB
- [ ] Add security scanning:
  - [ ] tfsec for Terraform vulnerabilities
  - [ ] checkov for compliance checks
- [ ] Create approval workflow for production changes
- [ ] Set up cost estimation in PR comments
- [ ] Document infrastructure change process

### 29. Set up CI/CD for application build and push to ECR
- [ ] Create separate workflows for each service:
  - [ ] Go API service (`.github/workflows/build-api.yml`)
  - [ ] Video worker service (`.github/workflows/build-worker.yml`)
  - [ ] Python recommendation service (`.github/workflows/build-recommendation.yml`)
  - [ ] React frontend (`.github/workflows/build-frontend.yml`)
- [ ] Implement for each workflow:
  - [ ] Docker build with multi-stage builds
  - [ ] Image vulnerability scanning (Trivy)
  - [ ] ECR login and push
  - [ ] Semantic versioning for tags
  - [ ] Update K8s deployment manifests
  - [ ] Deploy to appropriate environment (dev/staging/prod)
- [ ] Add environment promotion gates (manual approval)
- [ ] Create rollback mechanism

### 30. Set up frontend deployment pipeline
- [ ] Build React app (npm run build)
- [ ] Push to S3 bucket
- [ ] Invalidate CloudFront cache
- [ ] Verify deployment in staging first

### 31. Configure deployment notifications
- [ ] Slack integration for pipeline status
- [ ] Email notifications for failures
- [ ] Deployment status dashboard

---

## Phase 6: Production Hardening (Optional - Post MVP)

### 32. Add monitoring and observability stack
- [ ] Set up Prometheus for metrics collection
  - [ ] Deploy to EKS
  - [ ] Configure scrape configs for all services
  - [ ] Custom metrics for video processing, recommendations
- [ ] Deploy Grafana for visualization
  - [ ] Pre-built dashboards (cluster, services, application)
  - [ ] Alert rules and notification channels
- [ ] Centralized logging with ELK or Loki
  - [ ] Fluent Bit/Fluentd for log shipping
  - [ ] Log storage and querying
- [ ] Distributed tracing (optional: Jaeger/Tempo)

### 33. Implement distributed caching layer
- [ ] Deploy Redis on EKS or ElastiCache
- [ ] Cache strategies for:
  - [ ] User sessions
  - [ ] Movie metadata
  - [ ] Recommendation results
  - [ ] API responses
- [ ] Cache invalidation on data updates
- [ ] Redis monitoring and backups

### 34. Add comprehensive testing
- [ ] Unit tests for all services
- [ ] Integration tests for API flows
- [ ] Load testing (k6 or Locust)
  - [ ] Video upload/download stress tests
  - [ ] API endpoint performance tests
- [ ] Security testing (OWASP Top 10)
- [ ] Smoke tests for deployments

### 35. Set up backup and disaster recovery
- [ ] Database backups (MongoDB + RDS)
- [ ] S3 versioning and cross-region replication
- [ ] Disaster recovery runbook
- [ ] Regular backup testing

---

## Quick Start Commands

### Local Development (Docker Compose)
```bash
docker-compose up -d                    # Start LocalStack, MongoDB, Redis, etc.
go run main.go                          # Start API server
go run cmd/worker/main.go               # Start video worker
python app.py                           # Start recommendation service
```

### Local Kubernetes (Minikube)
```bash
minikube start
kubectl apply -f kubernetes/
kubectl port-forward svc/api-server 8080:8080
minikube dashboard                      # View cluster dashboard
```

### Deploy to AWS EKS
```bash
terraform init && terraform apply        # Create infrastructure
kubectl apply -f kubernetes/             # Deploy services
```

---

## Progress Tracking

| Phase | Status | Est. Time |
|-------|--------|-----------|
| Phase 1: Backend Video Processing | Not Started | 2-3 weeks |
| Phase 2: Recommendation Service | Not Started | 1-2 weeks |
| Phase 3: Kubernetes (Minikube) | Not Started | 1 week |
| Phase 4: Cloud Infrastructure | Not Started | 1-2 weeks |
| Phase 5: CI/CD Pipelines | Not Started | 1 week |
| Phase 6: Production Hardening | Not Started | 2-3 weeks |
| **Overall** | **Not Started** | **~10-15 weeks** |

---

## Dependencies to Install

- [ ] FFmpeg binary or Docker image
- [ ] Python 3.10+ with FastAPI, ChromaDB, sentence-transformers
- [ ] Docker & Docker Compose (latest)
- [ ] kubectl & Minikube
- [ ] Terraform & Ansible (latest)
- [ ] AWS CLI v2
- [ ] GitHub CLI (for local CI/CD testing)
- [ ] k6 or Locust (for load testing)

---

## Notes

- Start with **Phase 1** for immediate value (working video streaming)
- **Phase 2** adds intelligence without cloud costs
- **Phase 3** validates K8s readiness before AWS
- **Phase 4-5** are for production-scale deployments
- Estimate 10-15 weeks for complete implementation
- Keep LocalStack and Minikube running for local development after implementation
