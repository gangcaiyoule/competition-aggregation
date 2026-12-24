package errno

import "errors"

var (
	ErrCompetitionNotFound = errors.New("competition not found")
	ErrResearchRunNotFound = errors.New("research run not found")
	ErrResearchRunConflict = errors.New("research run conflict")
	ErrInvalidParameter    = errors.New("invalid parameter")
)
