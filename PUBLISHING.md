# Publishing Guide

This guide explains how to publish the app, container image, and Helm chart to GitHub for use with Zarf.

## Prerequisites

- GitHub account
- `gh` CLI authenticated (`gh auth login`)
- Docker installed
- Helm installed

## 1. Create GitHub Repository

```bash
# Create a new public repository
gh repo create zarf-showoff-app --public --source=. --push

# Or if repo already exists, just push
git remote add origin https://github.com/<your-username>/zarf-showoff-app.git
git push -u origin main
```

## 2. Publish Container Image to GHCR

GitHub Container Registry (ghcr.io) is the recommended registry for Zarf packages.

### Login to GHCR

```bash
# Login using GitHub CLI token
echo $(gh auth token) | docker login ghcr.io -u <your-username> --password-stdin
```

### Build and Push Image

```bash
# Set your GitHub username
export GITHUB_USER=<your-username>

# Build image
docker build -t ghcr.io/${GITHUB_USER}/zarf-showoff-app:latest .
docker build -t ghcr.io/${GITHUB_USER}/zarf-showoff-app:1.0.0 .

# Push images
docker push ghcr.io/${GITHUB_USER}/zarf-showoff-app:latest
docker push ghcr.io/${GITHUB_USER}/zarf-showoff-app:1.0.0
```

### Make Package Public (Optional)

By default, GHCR packages are private. To make public:

1. Go to `https://github.com/users/<your-username>/packages/container/zarf-showoff-app/settings`
2. Scroll to "Danger Zone"
3. Click "Change visibility" → "Public"

## 3. Publish Helm Chart

### Option A: Helm Chart as OCI Artifact (Recommended for Zarf)

Push the chart directly to GHCR as an OCI artifact:

```bash
export GITHUB_USER=<your-username>

# Package the chart
helm package chart/

# Login to GHCR for Helm
echo $(gh auth token) | helm registry login ghcr.io -u ${GITHUB_USER} --password-stdin

# Push chart to GHCR
helm push zarf-showoff-app-0.1.0.tgz oci://ghcr.io/${GITHUB_USER}/charts
```

The chart will be available at: `oci://ghcr.io/<your-username>/charts/zarf-showoff-app`

### Option B: GitHub Pages Helm Repository

Create a Helm repository using GitHub Pages:

```bash
# Create gh-pages branch
git checkout --orphan gh-pages
git rm -rf .

# Package chart
helm package ../chart  # (from a temp directory)

# Create index
helm repo index . --url https://<your-username>.github.io/zarf-showoff-app

# Commit and push
git add .
git commit -m "Helm chart release"
git push origin gh-pages

# Switch back to main
git checkout main
```

Enable GitHub Pages in repo settings (Settings → Pages → Source: gh-pages branch).

The chart will be available at:
```bash
helm repo add zarf-showoff https://<your-username>.github.io/zarf-showoff-app
helm install myapp zarf-showoff/zarf-showoff-app
```

## 4. GitHub Actions (Optional)

Automate image and chart publishing with GitHub Actions.

Create `.github/workflows/release.yaml`:

```yaml
name: Release

on:
  push:
    tags:
      - 'v*'

env:
  REGISTRY: ghcr.io
  IMAGE_NAME: ${{ github.repository }}

jobs:
  build-and-push:
    runs-on: ubuntu-latest
    permissions:
      contents: read
      packages: write

    steps:
      - uses: actions/checkout@v4

      - name: Log in to GHCR
        uses: docker/login-action@v3
        with:
          registry: ${{ env.REGISTRY }}
          username: ${{ github.actor }}
          password: ${{ secrets.GITHUB_TOKEN }}

      - name: Extract metadata
        id: meta
        uses: docker/metadata-action@v5
        with:
          images: ${{ env.REGISTRY }}/${{ env.IMAGE_NAME }}
          tags: |
            type=semver,pattern={{version}}
            type=semver,pattern={{major}}.{{minor}}
            type=raw,value=latest

      - name: Build and push image
        uses: docker/build-push-action@v5
        with:
          context: .
          push: true
          tags: ${{ steps.meta.outputs.tags }}
          labels: ${{ steps.meta.outputs.labels }}

      - name: Install Helm
        uses: azure/setup-helm@v3

      - name: Push Helm chart to GHCR
        run: |
          echo "${{ secrets.GITHUB_TOKEN }}" | helm registry login ghcr.io -u ${{ github.actor }} --password-stdin
          helm package chart/
          helm push zarf-showoff-app-*.tgz oci://ghcr.io/${{ github.repository_owner }}/charts
```

To trigger a release:

```bash
git tag v1.0.0
git push origin v1.0.0
```

## 5. Verify Published Artifacts

```bash
export GITHUB_USER=<your-username>

# Check image
docker pull ghcr.io/${GITHUB_USER}/zarf-showoff-app:latest

# Check Helm chart (OCI)
helm show chart oci://ghcr.io/${GITHUB_USER}/charts/zarf-showoff-app

# Or (GitHub Pages)
helm repo add zarf-showoff https://${GITHUB_USER}.github.io/zarf-showoff-app
helm search repo zarf-showoff
```

## Zarf Package Reference

Once published, use these references in your `zarf.yaml`:

```yaml
kind: ZarfPackageConfig
metadata:
  name: zarf-showoff-app
  version: 1.0.0

components:
  - name: zarf-showoff-app
    required: true
    charts:
      - name: zarf-showoff-app
        url: oci://ghcr.io/<your-username>/charts/zarf-showoff-app
        version: 0.1.0
    images:
      - ghcr.io/<your-username>/zarf-showoff-app:1.0.0
```

## Summary

| Artifact | Location |
|----------|----------|
| Source code | `github.com/<user>/zarf-showoff-app` |
| Container image | `ghcr.io/<user>/zarf-showoff-app:1.0.0` |
| Helm chart (OCI) | `oci://ghcr.io/<user>/charts/zarf-showoff-app` |
| Helm chart (Pages) | `https://<user>.github.io/zarf-showoff-app` |
