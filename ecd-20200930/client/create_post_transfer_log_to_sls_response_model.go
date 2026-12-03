// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreatePostTransferLogToSlsResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *CreatePostTransferLogToSlsResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *CreatePostTransferLogToSlsResponse
	GetStatusCode() *int32
	SetBody(v *CreatePostTransferLogToSlsResponseBody) *CreatePostTransferLogToSlsResponse
	GetBody() *CreatePostTransferLogToSlsResponseBody
}

type CreatePostTransferLogToSlsResponse struct {
	Headers    map[string]*string                      `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                  `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *CreatePostTransferLogToSlsResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s CreatePostTransferLogToSlsResponse) String() string {
	return dara.Prettify(s)
}

func (s CreatePostTransferLogToSlsResponse) GoString() string {
	return s.String()
}

func (s *CreatePostTransferLogToSlsResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *CreatePostTransferLogToSlsResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *CreatePostTransferLogToSlsResponse) GetBody() *CreatePostTransferLogToSlsResponseBody {
	return s.Body
}

func (s *CreatePostTransferLogToSlsResponse) SetHeaders(v map[string]*string) *CreatePostTransferLogToSlsResponse {
	s.Headers = v
	return s
}

func (s *CreatePostTransferLogToSlsResponse) SetStatusCode(v int32) *CreatePostTransferLogToSlsResponse {
	s.StatusCode = &v
	return s
}

func (s *CreatePostTransferLogToSlsResponse) SetBody(v *CreatePostTransferLogToSlsResponseBody) *CreatePostTransferLogToSlsResponse {
	s.Body = v
	return s
}

func (s *CreatePostTransferLogToSlsResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
