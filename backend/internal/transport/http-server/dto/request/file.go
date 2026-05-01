package request

type DownloadFile struct {
	FileID string `param:"file_id" validate:"required"`
}
