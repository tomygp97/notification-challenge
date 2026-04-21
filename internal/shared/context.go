package shared

import "context"

type ContextKey string

const UserIDKey ContextKey = "userID"

func GetUserID(ctx context.Context) (string, bool) {
	id, ok := ctx.Value(UserIDKey).(string)
	return id, ok
}
