// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteModelOperatorServiceRequest interface {
	dara.Model
	String() string
	GoString() string
	SetServiceId(v string) *DeleteModelOperatorServiceRequest
	GetServiceId() *string
}

type DeleteModelOperatorServiceRequest struct {
	// The ID of the model operator service to be released. You can obtain the ID by calling ListModelOperatorServices. The service must belong to the current account and the requested region.
	//
	// This parameter is required.
	//
	// example:
	//
	// adbpg-mo-123456789abc
	ServiceId *string `json:"ServiceId,omitempty" xml:"ServiceId,omitempty"`
}

func (s DeleteModelOperatorServiceRequest) String() string {
	return dara.Prettify(s)
}

func (s DeleteModelOperatorServiceRequest) GoString() string {
	return s.String()
}

func (s *DeleteModelOperatorServiceRequest) GetServiceId() *string {
	return s.ServiceId
}

func (s *DeleteModelOperatorServiceRequest) SetServiceId(v string) *DeleteModelOperatorServiceRequest {
	s.ServiceId = &v
	return s
}

func (s *DeleteModelOperatorServiceRequest) Validate() error {
	return dara.Validate(s)
}
