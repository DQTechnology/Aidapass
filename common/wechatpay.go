package common

import "time"

const WeChatV2ExpireWindow = 30 * time.Minute

func ResolveWeChatV2ExpireAt(createTime time.Time, fallback time.Time) time.Time {
	if !fallback.IsZero() {
		return fallback
	}
	if !createTime.IsZero() {
		return createTime.Add(WeChatV2ExpireWindow)
	}
	return time.Now().Add(WeChatV2ExpireWindow)
}
