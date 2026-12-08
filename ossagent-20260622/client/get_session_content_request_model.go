// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetSessionContentRequest interface {
	dara.Model
	String() string
	GoString() string
	SetEnv(v string) *GetSessionContentRequest
	GetEnv() *string
	SetSessionId(v string) *GetSessionContentRequest
	GetSessionId() *string
}

type GetSessionContentRequest struct {
	// The name of the dedicated environment for the agent.
	//
	// example:
	//
	// poc
	Env *string `json:"env,omitempty" xml:"env,omitempty"`
	// The session ID.
	//
	// example:
	//
	// UUID
	SessionId *string `json:"sessionId,omitempty" xml:"sessionId,omitempty"`
}

func (s GetSessionContentRequest) String() string {
	return dara.Prettify(s)
}

func (s GetSessionContentRequest) GoString() string {
	return s.String()
}

func (s *GetSessionContentRequest) GetEnv() *string {
	return s.Env
}

func (s *GetSessionContentRequest) GetSessionId() *string {
	return s.SessionId
}

func (s *GetSessionContentRequest) SetEnv(v string) *GetSessionContentRequest {
	s.Env = &v
	return s
}

func (s *GetSessionContentRequest) SetSessionId(v string) *GetSessionContentRequest {
	s.SessionId = &v
	return s
}

func (s *GetSessionContentRequest) Validate() error {
	return dara.Validate(s)
}
