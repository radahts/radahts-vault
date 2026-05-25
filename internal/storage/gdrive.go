package storage

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"runtime"
	"time"

	"github.com/zalando/go-keyring"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
	drive "google.golang.org/api/drive/v3"
	"google.golang.org/api/option"
)

const (
	keyringService = "radahts-vault"
	keyringUser    = "google-oauth-token"
	appDataScope   = "https://www.googleapis.com/auth/drive.appdata"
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
		return nil, fmt.Errorf("not authenticated: run 'vradahts auth google' first")
	}

	clientID, clientSecret, err := getCredentials()
	if err != nil {
		return nil, err
	}

	config := &oauth2.Config{
		ClientID:     clientID,
		ClientSecret: clientSecret,
		Endpoint:     google.Endpoint,
		Scopes:       []string{appDataScope},
	}

	client := config.Client(ctx, tok)
	service, err := drive.NewService(ctx, option.WithHTTPClient(client))
	if err != nil {
		return nil, fmt.Errorf("failed to create drive service: %w", err)
	}

	return &GDrive{service: service}, nil
}

// AuthGoogle lance le flow OAuth2 Desktop App, stocke le token dans le keyring.
func AuthGoogle(ctx context.Context) error {
	clientID, clientSecret, err := getCredentials()
	if err != nil {
		return err
	}

	oauthConfig := &oauth2.Config{
		ClientID:     clientID,
		ClientSecret: clientSecret,
		Endpoint:     google.Endpoint,
		Scopes:       []string{appDataScope},
	}

	// Lancer un listener sur localhost:0
	listener, err := net.Listen("tcp", "localhost:0")
	if err != nil {
		return fmt.Errorf("failed to start local server: %w", err)
	}
	defer listener.Close()

	redirectURL := fmt.Sprintf("http://%s/oauth/callback", listener.Addr().String())
	oauthConfig.RedirectURL = redirectURL

	verifier := oauth2.GenerateVerifier()
	authURL := oauthConfig.AuthCodeURL("state", oauth2.AccessTypeOffline, oauth2.S256ChallengeOption(verifier))

	fmt.Println("Opening browser for Google authentication...")
	openBrowser(authURL)

	codeChan := make(chan string, 1)
	errChan := make(chan error, 1)

	mux := http.NewServeMux()
	server := &http.Server{Addr: listener.Addr().String(), Handler: mux}
	mux.HandleFunc("/oauth/callback", func(w http.ResponseWriter, r *http.Request) {
		code := r.URL.Query().Get("code")
		if code == "" {
			errChan <- fmt.Errorf("authorization code not received")
			w.Write([]byte("Authorization failed. You can close this window."))
			return
		}
		codeChan <- code
		w.Write([]byte("Authentication successful! You can close this window."))
		go func() {
			time.Sleep(1 * time.Second)
			server.Close()
		}()
	})

	go func() {
		if err := server.Serve(listener); err != nil && err != http.ErrServerClosed {
			errChan <- err
		}
	}()

	var code string
	select {
	case code = <-codeChan:
	case err := <-errChan:
		return err
	case <-time.After(5 * time.Minute):
		return fmt.Errorf("authentication timeout")
	}

	tok, err := oauthConfig.Exchange(ctx, code, oauth2.VerifierOption(verifier))
	if err != nil {
		return fmt.Errorf("failed to exchange token: %w", err)
	}

	if err := saveToken(tok); err != nil {
		return fmt.Errorf("failed to save token: %w", err)
	}

	fmt.Println("Google account linked successfully.")
	return nil
}

// Injected at build time via -ldflags
var defaultClientID = ""
var defaultClientSecret = ""

func getCredentials() (string, string, error) {
	clientID := os.Getenv("RADAHTS_GOOGLE_CLIENT_ID")
	clientSecret := os.Getenv("RADAHTS_GOOGLE_CLIENT_SECRET")

	if clientID == "" {
		clientID = defaultClientID
	}
	if clientSecret == "" {
		clientSecret = defaultClientSecret
	}

	if clientID == "" {
		return "", "", fmt.Errorf(
			"no Google Client ID configured.\n" +
				"The maintainer must build with GOOGLE_CLIENT_ID and GOOGLE_CLIENT_SECRET,\n" +
				"or set RADAHTS_GOOGLE_CLIENT_ID / RADAHTS_GOOGLE_CLIENT_SECRET env vars.\n" +
				"See: https://console.cloud.google.com/apis/credentials")
	}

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

func openBrowser(url string) {
	var cmd string
	var args []string
	switch runtime.GOOS {
	case "darwin":
		cmd = "open"
		args = []string{url}
	case "windows":
		cmd = "cmd"
		args = []string{"/c", "start", url}
	default:
		cmd = "xdg-open"
		args = []string{url}
	}
	exec.Command(cmd, args...).Start()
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
