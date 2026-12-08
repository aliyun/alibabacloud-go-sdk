// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteModelOperatorServiceResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *DeleteModelOperatorServiceResponseBody
	GetRequestId() *string
	SetServiceId(v string) *DeleteModelOperatorServiceResponseBody
	GetServiceId() *string
}

type DeleteModelOperatorServiceResponseBody struct {
	// The request ID.
	//
	// example:
	//
	// ABB39CC3-4488-4857-905D-2E4A051D0521
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The ID of the model operator service accepted for release. The return of this field does not indicate that the cleanup of underlying resources is complete.
	//
	// example:
	//
	// adbpg-mo-123456789abc
	ServiceId *string `json:"ServiceId,omitempty" xml:"ServiceId,omitempty"`
}

func (s DeleteModelOperatorServiceResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DeleteModelOperatorServiceResponseBody) GoString() string {
	return s.String()
}

func (s *DeleteModelOperatorServiceResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DeleteModelOperatorServiceResponseBody) GetServiceId() *string {
	return s.ServiceId
}

func (s *DeleteModelOperatorServiceResponseBody) SetRequestId(v string) *DeleteModelOperatorServiceResponseBody {
	s.RequestId = &v
	return s
}

func (s *DeleteModelOperatorServiceResponseBody) SetServiceId(v string) *DeleteModelOperatorServiceResponseBody {
	s.ServiceId = &v
	return s
}

func (s *DeleteModelOperatorServiceResponseBody) Validate() error {
	return dara.Validate(s)
}
