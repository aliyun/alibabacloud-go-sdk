// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateDataSetRecordResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *CreateDataSetRecordResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *CreateDataSetRecordResponse
	GetStatusCode() *int32
	SetBody(v *CreateDataSetRecordResponseBody) *CreateDataSetRecordResponse
	GetBody() *CreateDataSetRecordResponseBody
}

type CreateDataSetRecordResponse struct {
	Headers    map[string]*string               `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                           `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *CreateDataSetRecordResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s CreateDataSetRecordResponse) String() string {
	return dara.Prettify(s)
}

func (s CreateDataSetRecordResponse) GoString() string {
	return s.String()
}

func (s *CreateDataSetRecordResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *CreateDataSetRecordResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *CreateDataSetRecordResponse) GetBody() *CreateDataSetRecordResponseBody {
	return s.Body
}

func (s *CreateDataSetRecordResponse) SetHeaders(v map[string]*string) *CreateDataSetRecordResponse {
	s.Headers = v
	return s
}

func (s *CreateDataSetRecordResponse) SetStatusCode(v int32) *CreateDataSetRecordResponse {
	s.StatusCode = &v
	return s
}

func (s *CreateDataSetRecordResponse) SetBody(v *CreateDataSetRecordResponseBody) *CreateDataSetRecordResponse {
	s.Body = v
	return s
}

func (s *CreateDataSetRecordResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
