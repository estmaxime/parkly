package utils

// avatarMIMEToExt maps supported image MIME types to their file extensions.
var avatarMIMEToExt = map[string]string{
	"image/jpeg": "jpg",
	"image/jpg":  "jpg",
	"image/png":  "png",
	"image/gif":  "gif",
	"image/webp": "webp",
}

func AvatarMIMEToExt(mimeType string) (string, bool) {
	ext, ok := avatarMIMEToExt[mimeType]
	return ext, ok
}
