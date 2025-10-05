package dtos

import "github.com/google/uuid"

type ByUUIDUri struct {
	ID uuid.UUID `uri:"id" binding:"required" example:"123e4567-e89b-12d3-a456-426655440000"`
}
