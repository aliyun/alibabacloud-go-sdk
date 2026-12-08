// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateModelOperatorApiKeyResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetApiKeyId(v int32) *CreateModelOperatorApiKeyResponseBody
	GetApiKeyId() *int32
	SetRequestId(v string) *CreateModelOperatorApiKeyResponseBody
	GetRequestId() *string
	SetStatus(v string) *CreateModelOperatorApiKeyResponseBody
	GetStatus() *string
}

type CreateModelOperatorApiKeyResponseBody struct {
	// The API key ID.
	//
	// example:
	//
	// 1
	ApiKeyId *int32 `json:"ApiKeyId,omitempty" xml:"ApiKeyId,omitempty"`
	// The request ID.
	//
	// example:
	//
	// ABB39CC3-4488-4857-905D-2E4A051D0521
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The acceptance status of the creation request. If the request is successfully accepted, the value is always Creating, which does not indicate that the API key is available. Call DescribeModelOperatorApiKey or ListModelOperatorApiKeys to query the subsequent status. You can obtain the endpoint only when the status is Running, and obtain the plaintext key by calling DescribeModelOperatorApiKey. Each call to this operation creates a new API key. Do not repeatedly call this operation to check the progress.
	//
	// example:
	//
	// Creating
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
}

func (s CreateModelOperatorApiKeyResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CreateModelOperatorApiKeyResponseBody) GoString() string {
	return s.String()
}

func (s *CreateModelOperatorApiKeyResponseBody) GetApiKeyId() *int32 {
	return s.ApiKeyId
}

func (s *CreateModelOperatorApiKeyResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CreateModelOperatorApiKeyResponseBody) GetStatus() *string {
	return s.Status
}

func (s *CreateModelOperatorApiKeyResponseBody) SetApiKeyId(v int32) *CreateModelOperatorApiKeyResponseBody {
	s.ApiKeyId = &v
	return s
}

func (s *CreateModelOperatorApiKeyResponseBody) SetRequestId(v string) *CreateModelOperatorApiKeyResponseBody {
	s.RequestId = &v
	return s
}

func (s *CreateModelOperatorApiKeyResponseBody) SetStatus(v string) *CreateModelOperatorApiKeyResponseBody {
	s.Status = &v
	return s
}

func (s *CreateModelOperatorApiKeyResponseBody) Validate() error {
	return dara.Validate(s)
}
