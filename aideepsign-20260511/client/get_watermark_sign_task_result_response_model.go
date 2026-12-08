// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetWatermarkSignTaskResultResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetWatermarkSignTaskResultResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetWatermarkSignTaskResultResponse
	GetStatusCode() *int32
	SetBody(v *GetWatermarkSignTaskResultResponseBody) *GetWatermarkSignTaskResultResponse
	GetBody() *GetWatermarkSignTaskResultResponseBody
}

type GetWatermarkSignTaskResultResponse struct {
	Headers    map[string]*string                      `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                  `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetWatermarkSignTaskResultResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetWatermarkSignTaskResultResponse) String() string {
	return dara.Prettify(s)
}

func (s GetWatermarkSignTaskResultResponse) GoString() string {
	return s.String()
}

func (s *GetWatermarkSignTaskResultResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetWatermarkSignTaskResultResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetWatermarkSignTaskResultResponse) GetBody() *GetWatermarkSignTaskResultResponseBody {
	return s.Body
}

func (s *GetWatermarkSignTaskResultResponse) SetHeaders(v map[string]*string) *GetWatermarkSignTaskResultResponse {
	s.Headers = v
	return s
}

func (s *GetWatermarkSignTaskResultResponse) SetStatusCode(v int32) *GetWatermarkSignTaskResultResponse {
	s.StatusCode = &v
	return s
}

func (s *GetWatermarkSignTaskResultResponse) SetBody(v *GetWatermarkSignTaskResultResponseBody) *GetWatermarkSignTaskResultResponse {
	s.Body = v
	return s
}

func (s *GetWatermarkSignTaskResultResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
