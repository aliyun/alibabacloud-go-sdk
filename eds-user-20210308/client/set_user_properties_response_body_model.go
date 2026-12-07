// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSetUserPropertiesResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *SetUserPropertiesResponseBody
	GetRequestId() *string
}

type SetUserPropertiesResponseBody struct {
	// The request ID.
	//
	// example:
	//
	// 1CBAFFAB-B697-4049-A9B1-67E1FC5F****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s SetUserPropertiesResponseBody) String() string {
	return dara.Prettify(s)
}

func (s SetUserPropertiesResponseBody) GoString() string {
	return s.String()
}

func (s *SetUserPropertiesResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *SetUserPropertiesResponseBody) SetRequestId(v string) *SetUserPropertiesResponseBody {
	s.RequestId = &v
	return s
}

func (s *SetUserPropertiesResponseBody) Validate() error {
	return dara.Validate(s)
}
