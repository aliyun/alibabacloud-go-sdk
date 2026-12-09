// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListAllNodeRequest interface {
	dara.Model
	String() string
	GoString() string
	SetExtended(v bool) *ListAllNodeRequest
	GetExtended() *bool
}

type ListAllNodeRequest struct {
	// Specifies whether to return the monitoring information of the nodes. Valid values:
	//
	// - true: Returns the monitoring information. This is the default value.
	//
	// - false: Does not return the monitoring information.
	//
	// example:
	//
	// false
	Extended *bool `json:"extended,omitempty" xml:"extended,omitempty"`
}

func (s ListAllNodeRequest) String() string {
	return dara.Prettify(s)
}

func (s ListAllNodeRequest) GoString() string {
	return s.String()
}

func (s *ListAllNodeRequest) GetExtended() *bool {
	return s.Extended
}

func (s *ListAllNodeRequest) SetExtended(v bool) *ListAllNodeRequest {
	s.Extended = &v
	return s
}

func (s *ListAllNodeRequest) Validate() error {
	return dara.Validate(s)
}
