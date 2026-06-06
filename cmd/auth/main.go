package main

import (
	"context"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"runtime"

	"github.com/zishan044/mcp-server-google-calender/internal/config"
	"github.com/zishan044/mcp-server-google-calender/internal/googleauth"
	"golang.org/x/oauth2"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	oauthCfg, err := googleauth.OAuthConfig(cfg)
	if err != nil {
		log.Fatal(err)
	}

	tok, err := tokenFromLoopback(oauthCfg)
	if err != nil {
		log.Fatal(err)
	}

	if err := googleauth.SaveToken(cfg.GoogleTokenFile, tok); err != nil {
		log.Fatal(err)
	}

	fmt.Fprintf(os.Stderr, "Saved token to %s\n", cfg.GoogleTokenFile)
}

func tokenFromLoopback(oauthCfg *oauth2.Config) (*oauth2.Token, error) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, fmt.Errorf("start local callback server: %w", err)
	}
	defer listener.Close()

	port := listener.Addr().(*net.TCPAddr).Port
	oauthCfg.RedirectURL = fmt.Sprintf("http://127.0.0.1:%d/", port)

	state := "state-token"
	authURL := oauthCfg.AuthCodeURL(state, oauth2.AccessTypeOffline, oauth2.ApprovalForce)

	fmt.Fprintf(os.Stderr, "Open this URL in your browser if it does not open automatically:\n%s\n\n", authURL)
	openBrowser(authURL)

	codeCh := make(chan string, 1)
	errCh := make(chan error, 1)

	srv := &http.Server{
		Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Query().Get("state") != state {
				http.Error(w, "invalid state", http.StatusBadRequest)
				errCh <- fmt.Errorf("invalid oauth state")
				return
			}
			code := r.URL.Query().Get("code")
			if code == "" {
				http.Error(w, "missing code", http.StatusBadRequest)
				errCh <- fmt.Errorf("missing authorization code")
				return
			}
			fmt.Fprint(w, "Authorization successful. You can close this tab and return to the terminal.")
			codeCh <- code
		}),
	}

	go func() {
		if err := srv.Serve(listener); err != nil && err != http.ErrServerClosed {
			errCh <- err
		}
	}()
	defer srv.Close()

	var code string
	select {
	case code = <-codeCh:
	case err := <-errCh:
		return nil, err
	}

	return oauthCfg.Exchange(context.Background(), code)
}

func openBrowser(url string) {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "linux":
		cmd = exec.Command("xdg-open", url)
	case "darwin":
		cmd = exec.Command("open", url)
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	default:
		return
	}
	_ = cmd.Start()
}
