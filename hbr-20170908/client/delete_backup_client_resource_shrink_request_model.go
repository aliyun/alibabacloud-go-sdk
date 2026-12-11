// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteBackupClientResourceShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetClientIdsShrink(v string) *DeleteBackupClientResourceShrinkRequest
	GetClientIdsShrink() *string
}

type DeleteBackupClientResourceShrinkRequest struct {
	// Deprecated
	//
	// The list of client IDs. You can specify up to 100 client IDs. The actual data type of this parameter is a list of strings. Specify the value in JSON array format, such as ["c-xxx1","c-xxx2"]. If you specify the value in object format, a BadRequest error is returned.
	//
	// This parameter is required.
	//
	// example:
	//
	// [\"c-********\"]
	ClientIdsShrink *string `json:"ClientIds,omitempty" xml:"ClientIds,omitempty"`
}

func (s DeleteBackupClientResourceShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s DeleteBackupClientResourceShrinkRequest) GoString() string {
	return s.String()
}

func (s *DeleteBackupClientResourceShrinkRequest) GetClientIdsShrink() *string {
	return s.ClientIdsShrink
}

func (s *DeleteBackupClientResourceShrinkRequest) SetClientIdsShrink(v string) *DeleteBackupClientResourceShrinkRequest {
	s.ClientIdsShrink = &v
	return s
}

func (s *DeleteBackupClientResourceShrinkRequest) Validate() error {
	return dara.Validate(s)
}
