# radahts-vault

CLI open source de gestion chiffrée de secrets mobiles, sans serveur, stocké dans le cloud personnel de l'utilisateur.

## Installation

### Homebrew (macOS / Linux)

```bash
brew install raucheacho/tap/vradahts
```

### Build from source

```bash
git clone https://github.com/raucheacho/radahts-vault.git
cd radahts-vault
make build
```

## Setup Google OAuth

1. Va sur [Google Cloud Console](https://console.cloud.google.com/)
2. Crée un projet → **APIs & Services** → **Credentials**
3. **Create Credentials** → **OAuth client ID** → **TV and Limited Input device**
4. Copie le `Client ID`
5. Active l'API **Google Drive API**

Pour les développeurs : embarque le `Client ID` dans le code (`internal/storage/gdrive.go`) ou utilise la variable d'environnement :
```bash
export RADAHTS_GOOGLE_CLIENT_ID="your-client-id"
```

## Usage

```bash
# 1. Initialise le vault dans ton projet
vradahts init

# 2. Authentifie-toi avec Google Drive (Device Flow)
vradahts auth google
# → Va sur https://www.google.com/device et entre le code affiché

# 3. Sauvegarde ton keystore Android
vradahts add android

# 4. Restaure sur une nouvelle machine
vradahts sync

# 5. Vérifie l'état du projet
vradahts doctor

# 6. Liste les backups
vradahts list
```

## Stack

- Go + Cobra
- AES-256-GCM + Argon2id
- Google Drive AppData (OAuth 2.0)
- Keyring OS natif pour les tokens

## Licence

MIT
