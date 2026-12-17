// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteUserClawRequest interface {
	dara.Model
	String() string
	GoString() string
	SetClawId(v string) *DeleteUserClawRequest
	GetClawId() *string
}

type DeleteUserClawRequest struct {
	// The unique ID of the SasClaw instance to be deleted. The ID is a 32-character hexadecimal string without hyphens, formatted as a UUID. This parameter is required. If it is empty, a PARAM_ERROR error is returned. If the instance does not exist or does not belong to the current account, a NOT_FOUND error is returned.
	//
	// example:
	//
	// b7e2f9a4c1d84e6f9a0b3c5d7e8f1a2b
	ClawId *string `json:"ClawId,omitempty" xml:"ClawId,omitempty"`
}

func (s DeleteUserClawRequest) String() string {
	return dara.Prettify(s)
}

func (s DeleteUserClawRequest) GoString() string {
	return s.String()
}

func (s *DeleteUserClawRequest) GetClawId() *string {
	return s.ClawId
}

func (s *DeleteUserClawRequest) SetClawId(v string) *DeleteUserClawRequest {
	s.ClawId = &v
	return s
}

func (s *DeleteUserClawRequest) Validate() error {
	return dara.Validate(s)
}
