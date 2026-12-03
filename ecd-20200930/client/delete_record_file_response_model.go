// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteRecordFileResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DeleteRecordFileResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DeleteRecordFileResponse
	GetStatusCode() *int32
	SetBody(v *DeleteRecordFileResponseBody) *DeleteRecordFileResponse
	GetBody() *DeleteRecordFileResponseBody
}

type DeleteRecordFileResponse struct {
	Headers    map[string]*string            `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                        `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DeleteRecordFileResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DeleteRecordFileResponse) String() string {
	return dara.Prettify(s)
}

func (s DeleteRecordFileResponse) GoString() string {
	return s.String()
}

func (s *DeleteRecordFileResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DeleteRecordFileResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DeleteRecordFileResponse) GetBody() *DeleteRecordFileResponseBody {
	return s.Body
}

func (s *DeleteRecordFileResponse) SetHeaders(v map[string]*string) *DeleteRecordFileResponse {
	s.Headers = v
	return s
}

func (s *DeleteRecordFileResponse) SetStatusCode(v int32) *DeleteRecordFileResponse {
	s.StatusCode = &v
	return s
}

func (s *DeleteRecordFileResponse) SetBody(v *DeleteRecordFileResponseBody) *DeleteRecordFileResponse {
	s.Body = v
	return s
}

func (s *DeleteRecordFileResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
