package auth

import "context"

type accessKey struct{}

func WithAccessToken(ctx context.Context, token string) context.Context {
	return context.WithValue(ctx, accessKey{}, token)
}

func AccessToken(ctx context.Context) string {
	token, _ := ctx.Value(accessKey{}).(string)
	return token
}
