// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetWorkspaceFileUrlResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetWorkspaceFileUrlResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetWorkspaceFileUrlResponse
	GetStatusCode() *int32
	SetBody(v *GetWorkspaceFileUrlResponseBody) *GetWorkspaceFileUrlResponse
	GetBody() *GetWorkspaceFileUrlResponseBody
}

type GetWorkspaceFileUrlResponse struct {
	Headers    map[string]*string               `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                           `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetWorkspaceFileUrlResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetWorkspaceFileUrlResponse) String() string {
	return dara.Prettify(s)
}

func (s GetWorkspaceFileUrlResponse) GoString() string {
	return s.String()
}

func (s *GetWorkspaceFileUrlResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetWorkspaceFileUrlResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetWorkspaceFileUrlResponse) GetBody() *GetWorkspaceFileUrlResponseBody {
	return s.Body
}

func (s *GetWorkspaceFileUrlResponse) SetHeaders(v map[string]*string) *GetWorkspaceFileUrlResponse {
	s.Headers = v
	return s
}

func (s *GetWorkspaceFileUrlResponse) SetStatusCode(v int32) *GetWorkspaceFileUrlResponse {
	s.StatusCode = &v
	return s
}

func (s *GetWorkspaceFileUrlResponse) SetBody(v *GetWorkspaceFileUrlResponseBody) *GetWorkspaceFileUrlResponse {
	s.Body = v
	return s
}

func (s *GetWorkspaceFileUrlResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
