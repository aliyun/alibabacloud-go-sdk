// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteBackupClientResourceRequest interface {
	dara.Model
	String() string
	GoString() string
	SetClientIds(v map[string]interface{}) *DeleteBackupClientResourceRequest
	GetClientIds() map[string]interface{}
}

type DeleteBackupClientResourceRequest struct {
	// Deprecated
	//
	// The list of client IDs. You can specify up to 100 client IDs. The actual data type of this parameter is a list of strings. Specify the value in JSON array format, such as ["c-xxx1","c-xxx2"]. If you specify the value in object format, a BadRequest error is returned.
	//
	// This parameter is required.
	//
	// example:
	//
	// [\"c-********\"]
	ClientIds map[string]interface{} `json:"ClientIds,omitempty" xml:"ClientIds,omitempty"`
}

func (s DeleteBackupClientResourceRequest) String() string {
	return dara.Prettify(s)
}

func (s DeleteBackupClientResourceRequest) GoString() string {
	return s.String()
}

func (s *DeleteBackupClientResourceRequest) GetClientIds() map[string]interface{} {
	return s.ClientIds
}

func (s *DeleteBackupClientResourceRequest) SetClientIds(v map[string]interface{}) *DeleteBackupClientResourceRequest {
	s.ClientIds = v
	return s
}

func (s *DeleteBackupClientResourceRequest) Validate() error {
	return dara.Validate(s)
}
