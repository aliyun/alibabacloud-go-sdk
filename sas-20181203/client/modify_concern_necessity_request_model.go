// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyConcernNecessityRequest interface {
	dara.Model
	String() string
	GoString() string
	SetConcernNecessity(v string) *ModifyConcernNecessityRequest
	GetConcernNecessity() *string
}

type ModifyConcernNecessityRequest struct {
	// The list of vulnerability priorities. Valid values:
	//
	// - asap: High.
	//
	// - later: Medium.
	//
	// - nntf: Low.
	//
	// example:
	//
	// asap,nntf
	ConcernNecessity *string `json:"ConcernNecessity,omitempty" xml:"ConcernNecessity,omitempty"`
}

func (s ModifyConcernNecessityRequest) String() string {
	return dara.Prettify(s)
}

func (s ModifyConcernNecessityRequest) GoString() string {
	return s.String()
}

func (s *ModifyConcernNecessityRequest) GetConcernNecessity() *string {
	return s.ConcernNecessity
}

func (s *ModifyConcernNecessityRequest) SetConcernNecessity(v string) *ModifyConcernNecessityRequest {
	s.ConcernNecessity = &v
	return s
}

func (s *ModifyConcernNecessityRequest) Validate() error {
	return dara.Validate(s)
}
