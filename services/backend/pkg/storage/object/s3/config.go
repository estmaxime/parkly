package s3

import "time"

type Config struct {
	// CredentialsFile is the path to the AWS shared credentials file.
	// If empty, the default credential chain is used (env vars, IAM role, etc.).
	CredentialsFile string `yaml:"credentials_file" json:"credentials_file" env:"S3_CREDENTIALS_FILE" env-default:"" validate:"required_without=AccessKeyID,omitempty,filepath"`

	// CredentialsProfile is the named profile inside the shared credentials file.
	CredentialsProfile string `yaml:"credentials_profile" json:"credentials_profile" env:"S3_CREDENTIALS_PROFILE" env-default:"default" validate:"required_without=AccessKeyID,omitempty,min=1,max=64"`

	// TokenValue is the token value for temporary credentials (e.g. from STS).
	TokenValue string `yaml:"token_value" json:"token_value" env:"S3_TOKEN_VALUE" env-default:"" validate:"required_without=CredentialsFile,omitempty,min=1,max=512"`

	// AccessKeyID is the AWS access key ID (required if not using credentials file).
	AccessKeyID string `yaml:"access_key_id" json:"access_key_id" env:"S3_ACCESS_KEY_ID" env-default:"" validate:"required_without=CredentialsFile,omitempty,min=1,max=128"`

	// SecretAccessKey is the AWS secret access key (required if not using credentials file).
	SecretAccessKey string `yaml:"secret_access_key" json:"secret_access_key" env:"S3_SECRET_ACCESS_KEY" env-default:"" validate:"required_without=CredentialsFile,omitempty,min=1,max=128"`

	// Region is the AWS region where the bucket resides (e.g. "eu-central-1").
	Region string `yaml:"region" json:"region" env:"S3_REGION" env-default:"auto" validate:"required,min=1,max=64"`

	// BucketName is the target S3 bucket for all object operations.
	BucketName string `yaml:"bucket_name" json:"bucket_name" env:"S3_BUCKET_NAME" validate:"required,min=3,max=63"`

	// Endpoint allows overriding the S3 endpoint (useful for MinIO / localstack).
	Endpoint string `yaml:"endpoint" json:"endpoint" env:"S3_ENDPOINT" env-default:"" validate:"omitempty,url"`

	// ForcePathStyle forces path-style addressing (required for MinIO / localstack).
	ForcePathStyle bool `yaml:"force_path_style" json:"force_path_style" env:"S3_FORCE_PATH_STYLE" env-default:"false"`

	// UploadLinkExpirationTime is the TTL for pre-signed upload URLs.
	UploadLinkExpirationTime time.Duration `yaml:"upload_link_expiration_time" json:"upload_link_expiration_time" env:"S3_UPLOAD_LINK_EXPIRATION_TIME" env-default:"15m" validate:"required,min=60000000000,max=43200000000000"`

	// DownloadLinkExpirationTime is the TTL for pre-signed download URLs.
	DownloadLinkExpirationTime time.Duration `yaml:"download_link_expiration_time" json:"download_link_expiration_time" env:"S3_DOWNLOAD_LINK_EXPIRATION_TIME" env-default:"1h" validate:"required,min=60000000000,max=43200000000000"`

	// MaxUploadSizeMB is the maximum allowed upload size in megabytes.
	MaxUploadSizeMB int `yaml:"max_upload_size_mb" json:"max_upload_size_mb" env:"S3_MAX_UPLOAD_SIZE_MB" env-default:"100" validate:"required,min=1,max=5120"`
}
