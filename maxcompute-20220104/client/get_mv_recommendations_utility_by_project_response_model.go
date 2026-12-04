// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetMvRecommendationsUtilityByProjectResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetMvRecommendationsUtilityByProjectResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetMvRecommendationsUtilityByProjectResponse
	GetStatusCode() *int32
	SetBody(v *GetMvRecommendationsUtilityByProjectResponseBody) *GetMvRecommendationsUtilityByProjectResponse
	GetBody() *GetMvRecommendationsUtilityByProjectResponseBody
}

type GetMvRecommendationsUtilityByProjectResponse struct {
	Headers    map[string]*string                                `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                            `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetMvRecommendationsUtilityByProjectResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetMvRecommendationsUtilityByProjectResponse) String() string {
	return dara.Prettify(s)
}

func (s GetMvRecommendationsUtilityByProjectResponse) GoString() string {
	return s.String()
}

func (s *GetMvRecommendationsUtilityByProjectResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetMvRecommendationsUtilityByProjectResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetMvRecommendationsUtilityByProjectResponse) GetBody() *GetMvRecommendationsUtilityByProjectResponseBody {
	return s.Body
}

func (s *GetMvRecommendationsUtilityByProjectResponse) SetHeaders(v map[string]*string) *GetMvRecommendationsUtilityByProjectResponse {
	s.Headers = v
	return s
}

func (s *GetMvRecommendationsUtilityByProjectResponse) SetStatusCode(v int32) *GetMvRecommendationsUtilityByProjectResponse {
	s.StatusCode = &v
	return s
}

func (s *GetMvRecommendationsUtilityByProjectResponse) SetBody(v *GetMvRecommendationsUtilityByProjectResponseBody) *GetMvRecommendationsUtilityByProjectResponse {
	s.Body = v
	return s
}

func (s *GetMvRecommendationsUtilityByProjectResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
