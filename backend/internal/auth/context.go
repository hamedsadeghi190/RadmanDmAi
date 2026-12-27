package auth

import "context"

func UserIDFromContext(ctx context.Context) string {
 id, _ := ctx.Value(userIDKey).(string)
 return id
}
