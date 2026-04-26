package local

type StorageConfig struct {
	Dir           string `yaml:"dir"              env:"LOCAL_STORAGE_DIR"              env-default:"./uploads"`
	MaxFileSizeMB int64  `yaml:"max_file_size_mb" env:"LOCAL_STORAGE_MAX_FILE_SIZE_MB" env-default:"10"`
}
