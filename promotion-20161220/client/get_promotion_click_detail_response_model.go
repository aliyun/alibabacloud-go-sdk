// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetPromotionClickDetailResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetPromotionClickDetailResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetPromotionClickDetailResponse
	GetStatusCode() *int32
	SetBody(v *GetPromotionClickDetailResponseBody) *GetPromotionClickDetailResponse
	GetBody() *GetPromotionClickDetailResponseBody
}

type GetPromotionClickDetailResponse struct {
	Headers    map[string]*string                   `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                               `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetPromotionClickDetailResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetPromotionClickDetailResponse) String() string {
	return dara.Prettify(s)
}

func (s GetPromotionClickDetailResponse) GoString() string {
	return s.String()
}

func (s *GetPromotionClickDetailResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetPromotionClickDetailResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetPromotionClickDetailResponse) GetBody() *GetPromotionClickDetailResponseBody {
	return s.Body
}

func (s *GetPromotionClickDetailResponse) SetHeaders(v map[string]*string) *GetPromotionClickDetailResponse {
	s.Headers = v
	return s
}

func (s *GetPromotionClickDetailResponse) SetStatusCode(v int32) *GetPromotionClickDetailResponse {
	s.StatusCode = &v
	return s
}

func (s *GetPromotionClickDetailResponse) SetBody(v *GetPromotionClickDetailResponseBody) *GetPromotionClickDetailResponse {
	s.Body = v
	return s
}

func (s *GetPromotionClickDetailResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
