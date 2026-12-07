// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetFuxiSensorResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetFuxiSensorResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetFuxiSensorResponse
	GetStatusCode() *int32
	SetBody(v *GetFuxiSensorResponseBody) *GetFuxiSensorResponse
	GetBody() *GetFuxiSensorResponseBody
}

type GetFuxiSensorResponse struct {
	Headers    map[string]*string         `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                     `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetFuxiSensorResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetFuxiSensorResponse) String() string {
	return dara.Prettify(s)
}

func (s GetFuxiSensorResponse) GoString() string {
	return s.String()
}

func (s *GetFuxiSensorResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetFuxiSensorResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetFuxiSensorResponse) GetBody() *GetFuxiSensorResponseBody {
	return s.Body
}

func (s *GetFuxiSensorResponse) SetHeaders(v map[string]*string) *GetFuxiSensorResponse {
	s.Headers = v
	return s
}

func (s *GetFuxiSensorResponse) SetStatusCode(v int32) *GetFuxiSensorResponse {
	s.StatusCode = &v
	return s
}

func (s *GetFuxiSensorResponse) SetBody(v *GetFuxiSensorResponseBody) *GetFuxiSensorResponse {
	s.Body = v
	return s
}

func (s *GetFuxiSensorResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
