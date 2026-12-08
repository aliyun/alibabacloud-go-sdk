// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteModelOperatorApiKeyResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetApiKeyId(v int32) *DeleteModelOperatorApiKeyResponseBody
	GetApiKeyId() *int32
	SetRequestId(v string) *DeleteModelOperatorApiKeyResponseBody
	GetRequestId() *string
}

type DeleteModelOperatorApiKeyResponseBody struct {
	// The ID of the API key whose deletion is accepted. The return of this field does not indicate that the underlying cleanup is complete.
	//
	// example:
	//
	// 1
	ApiKeyId *int32 `json:"ApiKeyId,omitempty" xml:"ApiKeyId,omitempty"`
	// The request ID. You can use this ID to locate and troubleshoot the request.
	//
	// example:
	//
	// ABB39CC3-4488-4857-905D-2E4A051D0521
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s DeleteModelOperatorApiKeyResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DeleteModelOperatorApiKeyResponseBody) GoString() string {
	return s.String()
}

func (s *DeleteModelOperatorApiKeyResponseBody) GetApiKeyId() *int32 {
	return s.ApiKeyId
}

func (s *DeleteModelOperatorApiKeyResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DeleteModelOperatorApiKeyResponseBody) SetApiKeyId(v int32) *DeleteModelOperatorApiKeyResponseBody {
	s.ApiKeyId = &v
	return s
}

func (s *DeleteModelOperatorApiKeyResponseBody) SetRequestId(v string) *DeleteModelOperatorApiKeyResponseBody {
	s.RequestId = &v
	return s
}

func (s *DeleteModelOperatorApiKeyResponseBody) Validate() error {
	return dara.Validate(s)
}
