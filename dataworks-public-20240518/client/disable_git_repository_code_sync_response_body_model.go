// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDisableGitRepositoryCodeSyncResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *DisableGitRepositoryCodeSyncResponseBody
	GetRequestId() *string
}

type DisableGitRepositoryCodeSyncResponseBody struct {
	// The request ID.
	//
	// example:
	//
	// request-id
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s DisableGitRepositoryCodeSyncResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DisableGitRepositoryCodeSyncResponseBody) GoString() string {
	return s.String()
}

func (s *DisableGitRepositoryCodeSyncResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DisableGitRepositoryCodeSyncResponseBody) SetRequestId(v string) *DisableGitRepositoryCodeSyncResponseBody {
	s.RequestId = &v
	return s
}

func (s *DisableGitRepositoryCodeSyncResponseBody) Validate() error {
	return dara.Validate(s)
}
