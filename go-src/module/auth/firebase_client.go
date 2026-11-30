package auth

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"
	"sync"

	firebase "firebase.google.com/go/v4"
	firebaseauth "firebase.google.com/go/v4/auth"
	"google.golang.org/api/option"
	"xr-game-server/dao/cfgdao"
)

type firebaseServiceAccount struct {
	Type        string `json:"type"`
	ProjectId   string `json:"project_id"`
	ClientEmail string `json:"client_email"`
	PrivateKey  string `json:"private_key"`
}

var (
	firebaseAuthClientMu  sync.Mutex
	firebaseAuthClient    *firebaseauth.Client
	firebaseAuthClientErr error
	firebaseAuthClientKey string
)

// ResetFirebaseAuthClient CMS 保存配置后重建 Firebase Admin 客户端.
func ResetFirebaseAuthClient() {
	firebaseAuthClientMu.Lock()
	defer firebaseAuthClientMu.Unlock()
	firebaseAuthClient = nil
	firebaseAuthClientErr = nil
	firebaseAuthClientKey = ""
}

func getFirebaseAuthClient(ctx context.Context) (*firebaseauth.Client, error) {
	cfg := cfgdao.GetFirebaseCfgCached()
	if cfg == nil {
		return nil, fmt.Errorf("firebase config is empty")
	}
	projectId := strings.TrimSpace(cfg.ProjectId)
	serviceAccountJson := strings.TrimSpace(cfg.ServiceAccountJson)
	if projectId == "" || serviceAccountJson == "" {
		return nil, fmt.Errorf("firebase config is incomplete")
	}

	clientKey := firebaseClientKey(projectId, serviceAccountJson)
	firebaseAuthClientMu.Lock()
	defer firebaseAuthClientMu.Unlock()
	if firebaseAuthClientKey == clientKey {
		return firebaseAuthClient, firebaseAuthClientErr
	}

	firebaseAuthClient, firebaseAuthClientErr = newFirebaseAuthClient(ctx, projectId, serviceAccountJson)
	firebaseAuthClientKey = clientKey
	return firebaseAuthClient, firebaseAuthClientErr
}

func verifyFirebaseIDToken(ctx context.Context, idToken string) (*firebaseauth.Token, error) {
	idToken = strings.TrimSpace(idToken)
	if idToken == "" || len(idToken) > 16384 {
		return nil, fmt.Errorf("firebase id token is invalid")
	}
	client, err := getFirebaseAuthClient(ctx)
	if err != nil {
		return nil, err
	}
	verifiedToken, err := client.VerifyIDToken(ctx, idToken)
	if err != nil {
		return nil, fmt.Errorf("verify firebase id token: %w", err)
	}
	if strings.TrimSpace(verifiedToken.UID) == "" {
		return nil, fmt.Errorf("firebase uid is empty")
	}
	return verifiedToken, nil
}

// verifyFirebaseCredentials 校验 ID Token; Firebase 登录须带可解析邮箱.
func verifyFirebaseCredentials(ctx context.Context, idToken string) (uid, email string, err error) {
	verifiedToken, err := verifyFirebaseIDToken(ctx, idToken)
	if err != nil {
		return "", "", err
	}
	uid = strings.TrimSpace(verifiedToken.UID)
	email = normalizeEmailKey(firebaseClaimString(verifiedToken.Claims, "email"))
	if email == "" {
		return uid, "", fmt.Errorf("firebase token has no email")
	}
	return uid, email, nil
}

func firebaseClaimString(claims map[string]interface{}, key string) string {
	if claims == nil || key == "" {
		return ""
	}
	raw, ok := claims[key]
	if !ok || raw == nil {
		return ""
	}
	switch v := raw.(type) {
	case string:
		return strings.TrimSpace(v)
	default:
		return strings.TrimSpace(fmt.Sprint(v))
	}
}

func newFirebaseAuthClient(ctx context.Context, projectId, serviceAccountJson string) (*firebaseauth.Client, error) {
	app, err := firebase.NewApp(
		ctx,
		&firebase.Config{ProjectID: projectId},
		option.WithCredentialsJSON([]byte(serviceAccountJson)),
	)
	if err != nil {
		return nil, fmt.Errorf("create firebase app: %w", err)
	}
	client, err := app.Auth(ctx)
	if err != nil {
		return nil, fmt.Errorf("create firebase auth client: %w", err)
	}
	return client, nil
}

func validateFirebaseConfig(ctx context.Context, projectId, serviceAccountJson string) error {
	projectId = strings.TrimSpace(projectId)
	serviceAccountJson = strings.TrimSpace(serviceAccountJson)
	if projectId == "" || serviceAccountJson == "" {
		return fmt.Errorf("firebase project id and service account json are required")
	}

	var serviceAccount firebaseServiceAccount
	if err := json.Unmarshal([]byte(serviceAccountJson), &serviceAccount); err != nil {
		return fmt.Errorf("parse firebase service account json: %w", err)
	}
	if serviceAccount.Type != "service_account" ||
		strings.TrimSpace(serviceAccount.ProjectId) == "" ||
		strings.TrimSpace(serviceAccount.ClientEmail) == "" ||
		strings.TrimSpace(serviceAccount.PrivateKey) == "" {
		return fmt.Errorf("firebase service account json is incomplete")
	}
	if serviceAccount.ProjectId != projectId {
		return fmt.Errorf("firebase project id does not match service account")
	}
	_, err := newFirebaseAuthClient(ctx, projectId, serviceAccountJson)
	return err
}

func firebaseClientKey(projectId, serviceAccountJson string) string {
	sum := sha256.Sum256([]byte(projectId + "\x00" + serviceAccountJson))
	return hex.EncodeToString(sum[:])
}
