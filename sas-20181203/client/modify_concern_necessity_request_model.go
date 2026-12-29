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
	SetResourceDirectoryAccountId(v string) *ModifyConcernNecessityRequest
	GetResourceDirectoryAccountId() *string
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
	ConcernNecessity           *string `json:"ConcernNecessity,omitempty" xml:"ConcernNecessity,omitempty"`
	ResourceDirectoryAccountId *string `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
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

func (s *ModifyConcernNecessityRequest) GetResourceDirectoryAccountId() *string {
	return s.ResourceDirectoryAccountId
}

func (s *ModifyConcernNecessityRequest) SetConcernNecessity(v string) *ModifyConcernNecessityRequest {
	s.ConcernNecessity = &v
	return s
}

func (s *ModifyConcernNecessityRequest) SetResourceDirectoryAccountId(v string) *ModifyConcernNecessityRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *ModifyConcernNecessityRequest) Validate() error {
	return dara.Validate(s)
}
