// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetExistUserResourceRegionResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetExistUserResourceRegionResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetExistUserResourceRegionResponse
	GetStatusCode() *int32
	SetBody(v *GetExistUserResourceRegionResponseBody) *GetExistUserResourceRegionResponse
	GetBody() *GetExistUserResourceRegionResponseBody
}

type GetExistUserResourceRegionResponse struct {
	Headers    map[string]*string                      `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                  `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetExistUserResourceRegionResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetExistUserResourceRegionResponse) String() string {
	return dara.Prettify(s)
}

func (s GetExistUserResourceRegionResponse) GoString() string {
	return s.String()
}

func (s *GetExistUserResourceRegionResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetExistUserResourceRegionResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetExistUserResourceRegionResponse) GetBody() *GetExistUserResourceRegionResponseBody {
	return s.Body
}

func (s *GetExistUserResourceRegionResponse) SetHeaders(v map[string]*string) *GetExistUserResourceRegionResponse {
	s.Headers = v
	return s
}

func (s *GetExistUserResourceRegionResponse) SetStatusCode(v int32) *GetExistUserResourceRegionResponse {
	s.StatusCode = &v
	return s
}

func (s *GetExistUserResourceRegionResponse) SetBody(v *GetExistUserResourceRegionResponseBody) *GetExistUserResourceRegionResponse {
	s.Body = v
	return s
}

func (s *GetExistUserResourceRegionResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
