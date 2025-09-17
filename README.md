# Usage

## Build Process

### Frontend

```bash
#! /bin/bash

docker build -t <your-docker-username>/quote-frontend:latest .
docker push <your-docker-username>/quote-frontend:latest
```

### Backend

```bash
#! /bin/bash

docker build -t <your-docker-username>/quote-backend-go:latest .
docker push <your-docker-username>/quote-backend-go:latest
```

## Runtime

- Check for minikube is running 
- Change your docker hub username in frontend-deployment.yaml and backend-deployment.yaml

```bash
#inside frontend folder deploy deployment and sevice
kubectl apply -f frontend-deployment.yaml

#inside backend folder deploy deployment and sevice
kubectl apply -f backend-deployment.yaml

#start tunnel
minikube service frontend-service
```