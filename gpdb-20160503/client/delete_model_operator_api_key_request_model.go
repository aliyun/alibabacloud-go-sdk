// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteModelOperatorApiKeyRequest interface {
	dara.Model
	String() string
	GoString() string
	SetApiKeyId(v int32) *DeleteModelOperatorApiKeyRequest
	GetApiKeyId() *int32
}

type DeleteModelOperatorApiKeyRequest struct {
	// The ID of the API key to delete. The value must be an integer greater than 0. You can obtain the ID by calling ListModelOperatorApiKeys.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1
	ApiKeyId *int32 `json:"ApiKeyId,omitempty" xml:"ApiKeyId,omitempty"`
}

func (s DeleteModelOperatorApiKeyRequest) String() string {
	return dara.Prettify(s)
}

func (s DeleteModelOperatorApiKeyRequest) GoString() string {
	return s.String()
}

func (s *DeleteModelOperatorApiKeyRequest) GetApiKeyId() *int32 {
	return s.ApiKeyId
}

func (s *DeleteModelOperatorApiKeyRequest) SetApiKeyId(v int32) *DeleteModelOperatorApiKeyRequest {
	s.ApiKeyId = &v
	return s
}

func (s *DeleteModelOperatorApiKeyRequest) Validate() error {
	return dara.Validate(s)
}
