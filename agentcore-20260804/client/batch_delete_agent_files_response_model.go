// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iBatchDeleteAgentFilesResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *BatchDeleteAgentFilesResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *BatchDeleteAgentFilesResponse
	GetStatusCode() *int32
	SetBody(v *BatchDeleteAgentFilesResponseBody) *BatchDeleteAgentFilesResponse
	GetBody() *BatchDeleteAgentFilesResponseBody
}

type BatchDeleteAgentFilesResponse struct {
	Headers    map[string]*string                 `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                             `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *BatchDeleteAgentFilesResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s BatchDeleteAgentFilesResponse) String() string {
	return dara.Prettify(s)
}

func (s BatchDeleteAgentFilesResponse) GoString() string {
	return s.String()
}

func (s *BatchDeleteAgentFilesResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *BatchDeleteAgentFilesResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *BatchDeleteAgentFilesResponse) GetBody() *BatchDeleteAgentFilesResponseBody {
	return s.Body
}

func (s *BatchDeleteAgentFilesResponse) SetHeaders(v map[string]*string) *BatchDeleteAgentFilesResponse {
	s.Headers = v
	return s
}

func (s *BatchDeleteAgentFilesResponse) SetStatusCode(v int32) *BatchDeleteAgentFilesResponse {
	s.StatusCode = &v
	return s
}

func (s *BatchDeleteAgentFilesResponse) SetBody(v *BatchDeleteAgentFilesResponseBody) *BatchDeleteAgentFilesResponse {
	s.Body = v
	return s
}

func (s *BatchDeleteAgentFilesResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
