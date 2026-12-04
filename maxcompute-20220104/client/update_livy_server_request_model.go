// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateLivyServerRequest interface {
	dara.Model
	String() string
	GoString() string
	SetErrMsg(v string) *UpdateLivyServerRequest
	GetErrMsg() *string
	SetStatus(v string) *UpdateLivyServerRequest
	GetStatus() *string
}

type UpdateLivyServerRequest struct {
	// The failure cause recorded when the target state is Failed.
	//
	// example:
	//
	// Livy server startup failed.
	ErrMsg *string `json:"errMsg,omitempty" xml:"errMsg,omitempty"`
	// The target state. Terminated indicates stopping the server, Restarting indicates restarting the server, and Failed indicates marking the server as failed. Only servers in the Terminated or Failed state can be restarted.
	//
	// example:
	//
	// Terminated
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
}

func (s UpdateLivyServerRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateLivyServerRequest) GoString() string {
	return s.String()
}

func (s *UpdateLivyServerRequest) GetErrMsg() *string {
	return s.ErrMsg
}

func (s *UpdateLivyServerRequest) GetStatus() *string {
	return s.Status
}

func (s *UpdateLivyServerRequest) SetErrMsg(v string) *UpdateLivyServerRequest {
	s.ErrMsg = &v
	return s
}

func (s *UpdateLivyServerRequest) SetStatus(v string) *UpdateLivyServerRequest {
	s.Status = &v
	return s
}

func (s *UpdateLivyServerRequest) Validate() error {
	return dara.Validate(s)
}
