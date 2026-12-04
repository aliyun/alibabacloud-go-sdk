// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iWriteEntityPortraitResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *WriteEntityPortraitResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *WriteEntityPortraitResponse
	GetStatusCode() *int32
	SetBody(v *WriteEntityPortraitResponseBody) *WriteEntityPortraitResponse
	GetBody() *WriteEntityPortraitResponseBody
}

type WriteEntityPortraitResponse struct {
	Headers    map[string]*string               `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                           `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *WriteEntityPortraitResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s WriteEntityPortraitResponse) String() string {
	return dara.Prettify(s)
}

func (s WriteEntityPortraitResponse) GoString() string {
	return s.String()
}

func (s *WriteEntityPortraitResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *WriteEntityPortraitResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *WriteEntityPortraitResponse) GetBody() *WriteEntityPortraitResponseBody {
	return s.Body
}

func (s *WriteEntityPortraitResponse) SetHeaders(v map[string]*string) *WriteEntityPortraitResponse {
	s.Headers = v
	return s
}

func (s *WriteEntityPortraitResponse) SetStatusCode(v int32) *WriteEntityPortraitResponse {
	s.StatusCode = &v
	return s
}

func (s *WriteEntityPortraitResponse) SetBody(v *WriteEntityPortraitResponseBody) *WriteEntityPortraitResponse {
	s.Body = v
	return s
}

func (s *WriteEntityPortraitResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
