package helpers

import (
	dtos "parkly-backend/internal/infrastructure/storage/postgres/dto"
)

// ScanParkingDTO scans a Postgres row into a ParkingDBDTO.
// The caller is responsible for converting to an entity via ToEntity().
func ScanParkingDTO(s interface{ Scan(dest ...any) error }) (*dtos.ParkingDBDTO, error) {
	var dto dtos.ParkingDBDTO
	if err := s.Scan(dto.ScanDest()...); err != nil {
		return nil, err
	}
	return &dto, nil
}
