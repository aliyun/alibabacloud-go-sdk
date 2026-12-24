// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iPutIncidentCommandRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCommandContent(v string) *PutIncidentCommandRequest
	GetCommandContent() *string
	SetSession(v string) *PutIncidentCommandRequest
	GetSession() *string
	SetToken(v string) *PutIncidentCommandRequest
	GetToken() *string
	SetWorkspace(v string) *PutIncidentCommandRequest
	GetWorkspace() *string
}

type PutIncidentCommandRequest struct {
	// The event command passed as a JSON string. The `command` field specifies the operation to execute. For example, `CLAIM` indicates claiming an event. Other fields depend on the selected command. When constructing an HTTP query string directly, URL-encode this value.
	//
	// This parameter is required.
	//
	// example:
	//
	// {"command":"CLAIM"}
	CommandContent *string `json:"commandContent,omitempty" xml:"commandContent,omitempty"`
	// The session JWT of the event handling page. This value is obtained from the `sessionId` parameter in the page URL and is used to identify the calling user and the workspace.
	//
	// example:
	//
	// [REDACTED JWT]
	Session *string `json:"session,omitempty" xml:"session,omitempty"`
	// The operation JWT used for event handling. When executing regular event commands, use an unexpired token that is issued after logon and matches the current calling identity.
	//
	// This parameter is required.
	//
	// example:
	//
	// [REDACTED JWT]
	Token *string `json:"token,omitempty" xml:"token,omitempty"`
	// The CloudMonitor workspace ID. When calling this operation from the console, pass the ID of the workspace to which the target event belongs.
	//
	// example:
	//
	// default-cms-1234567890123456-cn-hangzhou
	Workspace *string `json:"workspace,omitempty" xml:"workspace,omitempty"`
}

func (s PutIncidentCommandRequest) String() string {
	return dara.Prettify(s)
}

func (s PutIncidentCommandRequest) GoString() string {
	return s.String()
}

func (s *PutIncidentCommandRequest) GetCommandContent() *string {
	return s.CommandContent
}

func (s *PutIncidentCommandRequest) GetSession() *string {
	return s.Session
}

func (s *PutIncidentCommandRequest) GetToken() *string {
	return s.Token
}

func (s *PutIncidentCommandRequest) GetWorkspace() *string {
	return s.Workspace
}

func (s *PutIncidentCommandRequest) SetCommandContent(v string) *PutIncidentCommandRequest {
	s.CommandContent = &v
	return s
}

func (s *PutIncidentCommandRequest) SetSession(v string) *PutIncidentCommandRequest {
	s.Session = &v
	return s
}

func (s *PutIncidentCommandRequest) SetToken(v string) *PutIncidentCommandRequest {
	s.Token = &v
	return s
}

func (s *PutIncidentCommandRequest) SetWorkspace(v string) *PutIncidentCommandRequest {
	s.Workspace = &v
	return s
}

func (s *PutIncidentCommandRequest) Validate() error {
	return dara.Validate(s)
}
