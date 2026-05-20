# install k3s
curl -sfL https://get.k3s.io | sh -

# verificar
kubectl get nodes

# si kubectl da error de permisos
sudo chmod 644 /etc/rancher/k3s/k3s.yaml
export KUBECONFIG=/etc/rancher/k3s/k3s.yaml


# build images
docker build -t api-gateway:latest ./microservices/api-gateway
docker build -t auth-service:latest ./microservices/auth-service
docker build -t product-service:latest ./microservices/product-service
docker build -t inventory-service:latest ./microservices/inventory-service
docker build -t order-service:latest ./microservices/order-service
docker build -t notification-service:latest ./microservices/notification-service

# verificar builds
docker images | grep -E "api-gateway|auth-service|product-service|inventory-service|order-service|notification-service"

# guardar imágenes como tar
docker save api-gateway:latest -o infrastructure/k8s/images/api-gateway.tar
docker save auth-service:latest -o infrastructure/k8s/images/auth-service.tar
docker save product-service:latest -o infrastructure/k8s/images/product-service.tar
docker save inventory-service:latest -o infrastructure/k8s/images/inventory-service.tar
docker save order-service:latest -o infrastructure/k8s/images/order-service.tar
docker save notification-service:latest -o infrastructure/k8s/images/notification-service.tar

# import in k3s/containerd
sudo k3s ctr images import infrastructure/k8s/images/api-gateway.tar
sudo k3s ctr images import infrastructure/k8s/images/auth-service.tar
sudo k3s ctr images import infrastructure/k8s/images/product-service.tar
sudo k3s ctr images import infrastructure/k8s/images/inventory-service.tar
sudo k3s ctr images import infrastructure/k8s/images/order-service.tar
sudo k3s ctr images import infrastructure/k8s/images/notification-service.tar

# verify imported images
sudo k3s ctr images ls | grep -E "api-gateway|auth-service|product-service|inventory-service|order-service|notification-service"

# apply manifests
kubectl apply -f infrastructure/k8s/microservices/

# verify pods and services
kubectl get pods -n ecommerce
kubectl get svc -n ecommerce

# If pod fails
kubectl logs -n ecommerce deployment/product-service
kubectl logs -n ecommerce deployment/order-service
kubectl describe pod -n ecommerce <pod-name>

# test backend
curl http://localhost:30080/health


# stop microservices
kubectl scale deployment api-gateway -n ecommerce --replicas=0
kubectl scale deployment auth-service -n ecommerce --replicas=0
kubectl scale deployment product-service -n ecommerce --replicas=0
kubectl scale deployment inventory-service -n ecommerce --replicas=0
kubectl scale deployment order-service -n ecommerce --replicas=0
kubectl scale deployment notification-service -n ecommerce --replicas=0


# start again
kubectl scale deployment api-gateway -n ecommerce --replicas=1
kubectl scale deployment auth-service -n ecommerce --replicas=1
kubectl scale deployment product-service -n ecommerce --replicas=1
kubectl scale deployment inventory-service -n ecommerce --replicas=1
kubectl scale deployment order-service -n ecommerce --replicas=1
kubectl scale deployment notification-service -n ecommerce --replicas=1

# scale replicas
kubectl scale deployment api-gateway -n ecommerce --replicas=2
kubectl scale deployment auth-service -n ecommerce --replicas=2
kubectl scale deployment product-service -n ecommerce --replicas=2
kubectl scale deployment inventory-service -n ecommerce --replicas=2
kubectl scale deployment order-service -n ecommerce --replicas=2
kubectl scale deployment notification-service -n ecommerce --replicas=2

# destroy all
kubectl delete -f infrastructure/k8s/microservices/

# For rebuild specific service, for example order-service
docker build -t order-service:latest ./microservices/order-service
docker save order-service:latest -o infrastructure/k8s/images/order-service.tar
sudo k3s ctr images import infrastructure/k8s/images/order-service.tar
kubectl rollout restart deployment/order-service -n ecommerce


# clean images
docker rmi $(docker images -q)

# k3s vs k8s
https://www.researchgate.net/profile/Georgios-Papadopoulos-2/publication/389465530_Kubernetes_in_Edge_and_Cloud_Computing_A_Comparative_Study_of_K3s_K0s_MicroK8s_and_K8s/links/67c316528311ce680c791c59/Kubernetes-in-Edge-and-Cloud-Computing-A-Comparative-Study-of-K3s-K0s-MicroK8s-and-K8s.pdf


# endpoints
API Gateway: http://localhost:30080
Prometheus:  http://localhost:30090
Grafana:     http://localhost:30300
