// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetWorkspaceOperationResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetWorkspaceOperationResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetWorkspaceOperationResponse
	GetStatusCode() *int32
	SetBody(v *GetWorkspaceOperationResponseBody) *GetWorkspaceOperationResponse
	GetBody() *GetWorkspaceOperationResponseBody
}

type GetWorkspaceOperationResponse struct {
	Headers    map[string]*string                 `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                             `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetWorkspaceOperationResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetWorkspaceOperationResponse) String() string {
	return dara.Prettify(s)
}

func (s GetWorkspaceOperationResponse) GoString() string {
	return s.String()
}

func (s *GetWorkspaceOperationResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetWorkspaceOperationResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetWorkspaceOperationResponse) GetBody() *GetWorkspaceOperationResponseBody {
	return s.Body
}

func (s *GetWorkspaceOperationResponse) SetHeaders(v map[string]*string) *GetWorkspaceOperationResponse {
	s.Headers = v
	return s
}

func (s *GetWorkspaceOperationResponse) SetStatusCode(v int32) *GetWorkspaceOperationResponse {
	s.StatusCode = &v
	return s
}

func (s *GetWorkspaceOperationResponse) SetBody(v *GetWorkspaceOperationResponseBody) *GetWorkspaceOperationResponse {
	s.Body = v
	return s
}

func (s *GetWorkspaceOperationResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
