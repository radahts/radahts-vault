# Release Guide

## Workflow de release

Quand tu pousses un tag `v*` sur `main`, GitHub Actions lance automatiquement GoReleaser :

1. Build cross-platform (Darwin, Linux, Windows — amd64 + arm64)
2. Injection automatique des credentials Google OAuth via `ldflags`
3. Publication sur [GitHub Releases](https://github.com/radahts/radahts-vault/releases)
4. Mise à jour automatique du tap Homebrew et du bucket Scoop

## Secrets GitHub à configurer

Va sur :
```
https://github.com/radahts/radahts-vault/settings/secrets/actions
```

Ajoute les repository secrets suivants :

| Name | Value |
|---|---|
| `GOOGLE_CLIENT_ID` | *ton Google Cloud Desktop app client ID* |
| `GOOGLE_CLIENT_SECRET` | *ton Google Cloud client secret* |
| `HOMEBREW_TAP_TOKEN` | *ton PAT avec accès au repo `raucheacho/homebrew-tap`* |
| `SCOOP_BUCKET_TOKEN` | *ton PAT avec accès au repo `raucheacho/scoop-bucket`* |

> **Note** : `GITHUB_TOKEN` est injecté automatiquement par GitHub Actions, tu n'as pas besoin de le créer.

## Publier une release

```bash
git checkout main
git pull origin main

# Crée et pousse le tag
git tag v0.1.0
git push origin v0.1.0
```

Le workflow se lance automatiquement. Tu peux suivre sa progression dans l'onglet **Actions** du repo.

## Build local

```bash
# Build simple (binaire local)
make build

# Build avec credentials personnalisés
GOOGLE_CLIENT_ID="ton-id" GOOGLE_CLIENT_SECRET="ton-secret" make build

# Build cross-platform
make build-all

# Run tests
make test
```

## Vérifier que les credentials sont bien injectés

```bash
strings ./vradahts | grep "googleusercontent.com"
```

Tu devrais voir ton `client_id` dans la sortie.
