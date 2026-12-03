// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iTestCleanupRequest interface {
	dara.Model
	String() string
	GoString() string
	SetServerId(v string) *TestCleanupRequest
	GetServerId() *string
}

type TestCleanupRequest struct {
	// Protected server ID
	//
	// example:
	//
	// sr-000cvyfewfi6fzi9zoql
	ServerId *string `json:"ServerId,omitempty" xml:"ServerId,omitempty"`
}

func (s TestCleanupRequest) String() string {
	return dara.Prettify(s)
}

func (s TestCleanupRequest) GoString() string {
	return s.String()
}

func (s *TestCleanupRequest) GetServerId() *string {
	return s.ServerId
}

func (s *TestCleanupRequest) SetServerId(v string) *TestCleanupRequest {
	s.ServerId = &v
	return s
}

func (s *TestCleanupRequest) Validate() error {
	return dara.Validate(s)
}
