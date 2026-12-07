// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteSamlIdpMetadataResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *DeleteSamlIdpMetadataResponseBody
	GetRequestId() *string
}

type DeleteSamlIdpMetadataResponseBody struct {
	// The unique ID of the request.
	//
	// example:
	//
	// 1CBAFFAB-B697-4049-A9B1-67E1FC5F****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s DeleteSamlIdpMetadataResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DeleteSamlIdpMetadataResponseBody) GoString() string {
	return s.String()
}

func (s *DeleteSamlIdpMetadataResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DeleteSamlIdpMetadataResponseBody) SetRequestId(v string) *DeleteSamlIdpMetadataResponseBody {
	s.RequestId = &v
	return s
}

func (s *DeleteSamlIdpMetadataResponseBody) Validate() error {
	return dara.Validate(s)
}
