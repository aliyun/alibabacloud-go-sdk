// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iConfigSetUpdateResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetId(v string) *ConfigSetUpdateResponseBody
	GetId() *string
	SetRequestId(v string) *ConfigSetUpdateResponseBody
	GetRequestId() *string
}

type ConfigSetUpdateResponseBody struct {
	// The ID of the configuration set.
	//
	// example:
	//
	// a3xxxfee-f95e-459c-a15e-fd5xxxxxx1ba
	Id *string `json:"Id,omitempty" xml:"Id,omitempty"`
	// The ID of the request.
	//
	// example:
	//
	// 01A17B27-D521-50DB-872A-2C4C786A304E
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s ConfigSetUpdateResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ConfigSetUpdateResponseBody) GoString() string {
	return s.String()
}

func (s *ConfigSetUpdateResponseBody) GetId() *string {
	return s.Id
}

func (s *ConfigSetUpdateResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ConfigSetUpdateResponseBody) SetId(v string) *ConfigSetUpdateResponseBody {
	s.Id = &v
	return s
}

func (s *ConfigSetUpdateResponseBody) SetRequestId(v string) *ConfigSetUpdateResponseBody {
	s.RequestId = &v
	return s
}

func (s *ConfigSetUpdateResponseBody) Validate() error {
	return dara.Validate(s)
}
