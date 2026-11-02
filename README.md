# gooperator

[![Go Version](https://shields.io)](https://golang.org)
[![Kubernetes](https://shields.io)](https://kubernetes.io)
[![Framework](https://shields.io)](https://kubebuilder.io)

Un opérateur Kubernetes natif, hautement résilient, écrit en **Go** à l'aide du framework **Kubebuilder** (`controller-runtime`). Ce projet démontre l'automatisation avancée et de bout en bout du cycle de vie, du réseau, du stockage et de la configuration d'une API conteneurisée sur Kubernetes.

---

## 🚀 Fonctionnalités Clés & Architecture (LinkedIn Highlights )

Ce contrôleur implémente les patterns de conception les plus robustes de l'ingénierie logicielle Cloud Native :

* **Orchestration Réseau Autonome (Nouveau) :** Génération et réconciliation idempotente d'un **Service Kubernetes** (`ClusterIP`/`NodePort`). Le trafic réseau externe/interne est automatiquement routé vers les Pods applicatifs via des sélecteurs de labels stricts.
* **Gestion du Stockage Éphémère Partitionné :** Déclaration, cycle de vie et montage automatique d'un volume partagé de type `EmptyDir` à la racine absolue du conteneur (`/app/uploads`), assurant l'intégrité du stockage pour l'application.
* **Configuration Dynamique Découplée :** Injection à la volée de variables d'environnement applicatives (`APP_NAME`, `APP_ENV`, `PORT`, `APP_VERSION`, `APP_AUTHOR`) à partir d'une `ConfigMap` spécifiée de façon dynamique dans le manifeste de la ressource (`spec.configMapName`).
* **Observabilité Descendante & Self-Healing :** Analyse en continu des structures internes de Kubernetes pour mettre à jour les composants applicatifs et consigner proactivement les pannes en cas d'erreurs critiques de runtime (`CrashLoopBackOff`, `ImagePullBackOff`, `ErrImagePull`, ou codes d'arrêt anormaux).
* **Conformité aux Standards Kubernetes :** Utilisation systématique du mécanisme atomique `Patch` (`client.MergeFrom`) pour éviter les conflits d'écriture concurrents (*Optimistic Locking*) et implémentation rigoureuse des `OwnerReferences` pour un nettoyage propre via le *Garbage Collector* de Kubernetes.

---

## 🛠️ Spécifications Techniques

* **Langage & Outils :** Go (v1.24.6+), Docker, Kustomize, Kubebuilder.
* **Qualité du code :** 100% de réussite sur la suite de validations unitaires via le framework de test isolé `envtest`.
* **Règles RBAC :** Gestion granulaire du principe de moindre privilège (Déploiements, Pods, Services, ConfigMaps).

---

## 🏁 Getting Started

### Prerequisites
- Go version v1.24.6+
- Docker-Desktop, Minikube ou Kind.
- Kubectl installé et connecté à votre cluster.

### To Deploy on the Cluster

**1. Installez la Custom Resource Definition (CRD) sur le cluster :**
```sh
make install
```

**2. Lancez le contrôleur localement en mode développement :**
```sh
make run
```

**3. Déployez l'environnement applicatif complet (Exemples) :**

Dans un autre terminal, appliquez les manifests de test fournis dans le dossier `config/samples/` :
```sh
kubectl apply -k config/samples/
```

### 📋 Exemples des ressources déployées :

#### La Configuration (`config/samples/configmap.yaml`) :
```yaml
apiVersion: v1
kind: ConfigMap
metadata:
  name: maconfig-gooperator
  namespace: default
data:
  APP_NAME: "go-backend du 02/11"
  APP_ENV: "formation"
  PORT: "8089"
  APP_VERSION: "1.12"
  APP_AUTHOR: "SenIT"
```

#### Votre Custom Resource (`config/samples/moncrds_v2beta2_goapi.yaml`) :
```yaml
apiVersion: ://senitdev.com
kind: GoApi
metadata:
  labels:
    app: gooperator
  name: goapi-sample
spec:
  replicas: 3
  image: demo-backend-upload:v1
  port: 8086
  configMapName: "maconfig-gooperator"
```

---

## 🧪 Validation & Tests

L'ensemble de la logique du contrôleur (convergence des réplicas, création du déploiement, injection réseau du service et détection d'erreurs) est validé par des tests automatisés.

Pour exécuter la suite de tests unitaires :
```sh
make test
```

---

## 🧹 To Uninstall

Pour nettoyer l'intégralité des ressources de test et désinstaller le contrôleur :
```sh
kubectl delete -k config/samples/
make uninstall
```

---

## 📄 License

Copyright 2026. Protégé sous les termes de la Licence **Apache 2.0**.
