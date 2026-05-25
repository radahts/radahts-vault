package storage

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"time"

	"github.com/zalando/go-keyring"
	"golang.org/x/oauth2"
	drive "google.golang.org/api/drive/v3"
	"google.golang.org/api/option"
)

const (
	keyringService = "radahts-vault"
	keyringUser    = "google-oauth-token"
	appDataScope   = "https://www.googleapis.com/auth/drive.appdata"

	deviceCodeURL = "https://oauth2.googleapis.com/device/code"
	tokenURL      = "https://oauth2.googleapis.com/token"
)

// GDrive implémente Backend pour Google Drive AppData.
type GDrive struct {
	service *drive.Service
}

// NewGDrive crée un backend GDrive. Il récupère le token depuis le keyring
// ou retourne une erreur si l'utilisateur n'est pas authentifié.
func NewGDrive(ctx context.Context) (*GDrive, error) {
	tok, err := loadToken()
	if err != nil {
		return nil, fmt.Errorf("not authenticated: run 'radahts-vault auth google' first")
	}

	clientID, clientSecret, err := getCredentials()
	if err != nil {
		return nil, err
	}

	config := &oauth2.Config{
		ClientID:     clientID,
		ClientSecret: clientSecret,
		Endpoint: oauth2.Endpoint{
			TokenURL: tokenURL,
		},
		Scopes: []string{appDataScope},
	}

	client := config.Client(ctx, tok)
	service, err := drive.NewService(ctx, option.WithHTTPClient(client))
	if err != nil {
		return nil, fmt.Errorf("failed to create drive service: %w", err)
	}

	return &GDrive{service: service}, nil
}

type deviceCodeResponse struct {
	DeviceCode      string `json:"device_code"`
	UserCode        string `json:"user_code"`
	VerificationURL string `json:"verification_url"`
	ExpiresIn       int    `json:"expires_in"`
	Interval        int    `json:"interval"`
}

type tokenResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	TokenType    string `json:"token_type"`
	ExpiresIn    int    `json:"expires_in"`
	Error        string `json:"error"`
	ErrorDesc    string `json:"error_description"`
}

// AuthGoogle lance le OAuth 2.0 Device Authorization Grant.
func AuthGoogle(ctx context.Context) error {
	clientID, clientSecret, err := getCredentials()
	if err != nil {
		return err
	}

	// 1. Demander un device code
	data := url.Values{}
	data.Set("client_id", clientID)
	data.Set("scope", appDataScope)
	if clientSecret != "" {
		data.Set("client_secret", clientSecret)
	}

	resp, err := http.PostForm(deviceCodeURL, data)
	if err != nil {
		return fmt.Errorf("failed to request device code: %w", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("device code request failed: %s", string(body))
	}

	var deviceCode deviceCodeResponse
	if err := json.Unmarshal(body, &deviceCode); err != nil {
		return fmt.Errorf("failed to parse device code response: %w", err)
	}

	fmt.Printf("\nGo to %s and enter code: %s\n\n", deviceCode.VerificationURL, deviceCode.UserCode)
	fmt.Println("Waiting for authorization...")

	// 2. Polling pour le token
	interval := time.Duration(deviceCode.Interval) * time.Second
	if interval < 5*time.Second {
		interval = 5 * time.Second
	}
	expiresAt := time.Now().Add(time.Duration(deviceCode.ExpiresIn) * time.Second)

	for time.Now().Before(expiresAt) {
		time.Sleep(interval)

		tokenData := url.Values{}
		tokenData.Set("client_id", clientID)
		if clientSecret != "" {
			tokenData.Set("client_secret", clientSecret)
		}
		tokenData.Set("device_code", deviceCode.DeviceCode)
		tokenData.Set("grant_type", "urn:ietf:params:oauth:grant-type:device_code")

		resp, err := http.PostForm(tokenURL, tokenData)
		if err != nil {
			continue
		}
		tokenBody, _ := io.ReadAll(resp.Body)
		resp.Body.Close()

		var tokResp tokenResponse
		if err := json.Unmarshal(tokenBody, &tokResp); err != nil {
			continue
		}

		if tokResp.Error == "authorization_pending" {
			continue
		}
		if tokResp.Error == "slow_down" {
			interval += 5 * time.Second
			continue
		}
		if tokResp.Error == "access_denied" {
			return fmt.Errorf("authorization denied by user")
		}
		if tokResp.Error == "expired_token" {
			return fmt.Errorf("device code expired")
		}
		if tokResp.Error != "" {
			return fmt.Errorf("oauth error: %s - %s", tokResp.Error, tokResp.ErrorDesc)
		}

		// Succès
		tok := &oauth2.Token{
			AccessToken:  tokResp.AccessToken,
			RefreshToken: tokResp.RefreshToken,
			TokenType:    tokResp.TokenType,
		}
		if tokResp.ExpiresIn > 0 {
			tok.Expiry = time.Now().Add(time.Duration(tokResp.ExpiresIn) * time.Second)
		}

		if err := saveToken(tok); err != nil {
			return fmt.Errorf("failed to save token: %w", err)
		}

		fmt.Println("Google account linked successfully.")
		return nil
	}

	return fmt.Errorf("authentication timeout")
}

func getCredentials() (string, string, error) {
	clientID := os.Getenv("RADAHTS_GOOGLE_CLIENT_ID")
	if clientID == "" {
		// Client ID par défaut peut être embarqué ici pour une distribution officielle
		return "", "", fmt.Errorf("RADAHTS_GOOGLE_CLIENT_ID is not set")
	}
	clientSecret := os.Getenv("RADAHTS_GOOGLE_CLIENT_SECRET")
	return clientID, clientSecret, nil
}

func loadToken() (*oauth2.Token, error) {
	data, err := keyring.Get(keyringService, keyringUser)
	if err != nil {
		return nil, err
	}
	var tok oauth2.Token
	if err := json.Unmarshal([]byte(data), &tok); err != nil {
		return nil, err
	}
	return &tok, nil
}

func saveToken(tok *oauth2.Token) error {
	data, err := json.Marshal(tok)
	if err != nil {
		return err
	}
	return keyring.Set(keyringService, keyringUser, string(data))
}

// Upload envoie des données dans Google Drive AppData.
func (g *GDrive) Upload(name string, data []byte) error {
	f := &drive.File{
		Name:    name,
		Parents: []string{"appDataFolder"},
	}

	// Supprimer l'ancien fichier avec le même nom si existant
	files, err := g.List()
	if err == nil {
		for _, file := range files {
			if file.Name == name {
				_ = g.Delete(file.Name)
				break
			}
		}
	}

	_, err = g.service.Files.Create(f).Media(bytes.NewReader(data)).Do()
	if err != nil {
		return fmt.Errorf("upload failed: %w", err)
	}
	return nil
}

// Download télécharge un fichier depuis AppData par son nom.
func (g *GDrive) Download(name string) ([]byte, error) {
	files, err := g.List()
	if err != nil {
		return nil, err
	}

	var fileID string
	for _, f := range files {
		if f.Name == name {
			fileID = f.ID
			break
		}
	}
	if fileID == "" {
		return nil, fmt.Errorf("file not found: %s", name)
	}

	resp, err := g.service.Files.Get(fileID).Download()
	if err != nil {
		return nil, fmt.Errorf("download failed: %w", err)
	}
	defer resp.Body.Close()

	return io.ReadAll(resp.Body)
}

// List liste les fichiers dans AppData.
func (g *GDrive) List() ([]FileInfo, error) {
	files := []FileInfo{}
	pageToken := ""
	for {
		call := g.service.Files.List().Spaces("appDataFolder").Fields("files(id,name,size),nextPageToken")
		if pageToken != "" {
			call = call.PageToken(pageToken)
		}
		r, err := call.Do()
		if err != nil {
			return nil, fmt.Errorf("list failed: %w", err)
		}
		for _, f := range r.Files {
			files = append(files, FileInfo{
				Name: f.Name,
				ID:   f.Id,
				Size: f.Size,
			})
		}
		pageToken = r.NextPageToken
		if pageToken == "" {
			break
		}
	}
	return files, nil
}

// Delete supprime un fichier AppData par son nom.
func (g *GDrive) Delete(name string) error {
	files, err := g.List()
	if err != nil {
		return err
	}
	for _, f := range files {
		if f.Name == name {
			return g.service.Files.Delete(f.ID).Do()
		}
	}
	return fmt.Errorf("file not found: %s", name)
}
