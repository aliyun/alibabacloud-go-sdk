// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetJobWorkspaceFileUrlResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetJobWorkspaceFileUrlResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetJobWorkspaceFileUrlResponse
	GetStatusCode() *int32
	SetBody(v *GetJobWorkspaceFileUrlResponseBody) *GetJobWorkspaceFileUrlResponse
	GetBody() *GetJobWorkspaceFileUrlResponseBody
}

type GetJobWorkspaceFileUrlResponse struct {
	Headers    map[string]*string                  `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                              `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetJobWorkspaceFileUrlResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetJobWorkspaceFileUrlResponse) String() string {
	return dara.Prettify(s)
}

func (s GetJobWorkspaceFileUrlResponse) GoString() string {
	return s.String()
}

func (s *GetJobWorkspaceFileUrlResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetJobWorkspaceFileUrlResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetJobWorkspaceFileUrlResponse) GetBody() *GetJobWorkspaceFileUrlResponseBody {
	return s.Body
}

func (s *GetJobWorkspaceFileUrlResponse) SetHeaders(v map[string]*string) *GetJobWorkspaceFileUrlResponse {
	s.Headers = v
	return s
}

func (s *GetJobWorkspaceFileUrlResponse) SetStatusCode(v int32) *GetJobWorkspaceFileUrlResponse {
	s.StatusCode = &v
	return s
}

func (s *GetJobWorkspaceFileUrlResponse) SetBody(v *GetJobWorkspaceFileUrlResponseBody) *GetJobWorkspaceFileUrlResponse {
	s.Body = v
	return s
}

func (s *GetJobWorkspaceFileUrlResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
