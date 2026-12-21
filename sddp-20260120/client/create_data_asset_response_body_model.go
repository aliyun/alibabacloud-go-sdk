// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateDataAssetResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *CreateDataAssetResponseBody
	GetRequestId() *string
}

type CreateDataAssetResponseBody struct {
	// The unique identifier of the API request, which is used for troubleshooting.
	//
	// example:
	//
	// A1B2C3D4-12AB-34CD-56EF-7890ABCDEF12
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s CreateDataAssetResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CreateDataAssetResponseBody) GoString() string {
	return s.String()
}

func (s *CreateDataAssetResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CreateDataAssetResponseBody) SetRequestId(v string) *CreateDataAssetResponseBody {
	s.RequestId = &v
	return s
}

func (s *CreateDataAssetResponseBody) Validate() error {
	return dara.Validate(s)
}
