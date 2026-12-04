// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetAutoClusterEstimatedUtilityByProjectResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetAutoClusterEstimatedUtilityByProjectResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetAutoClusterEstimatedUtilityByProjectResponse
	GetStatusCode() *int32
	SetBody(v *GetAutoClusterEstimatedUtilityByProjectResponseBody) *GetAutoClusterEstimatedUtilityByProjectResponse
	GetBody() *GetAutoClusterEstimatedUtilityByProjectResponseBody
}

type GetAutoClusterEstimatedUtilityByProjectResponse struct {
	Headers    map[string]*string                                   `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                               `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetAutoClusterEstimatedUtilityByProjectResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetAutoClusterEstimatedUtilityByProjectResponse) String() string {
	return dara.Prettify(s)
}

func (s GetAutoClusterEstimatedUtilityByProjectResponse) GoString() string {
	return s.String()
}

func (s *GetAutoClusterEstimatedUtilityByProjectResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetAutoClusterEstimatedUtilityByProjectResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetAutoClusterEstimatedUtilityByProjectResponse) GetBody() *GetAutoClusterEstimatedUtilityByProjectResponseBody {
	return s.Body
}

func (s *GetAutoClusterEstimatedUtilityByProjectResponse) SetHeaders(v map[string]*string) *GetAutoClusterEstimatedUtilityByProjectResponse {
	s.Headers = v
	return s
}

func (s *GetAutoClusterEstimatedUtilityByProjectResponse) SetStatusCode(v int32) *GetAutoClusterEstimatedUtilityByProjectResponse {
	s.StatusCode = &v
	return s
}

func (s *GetAutoClusterEstimatedUtilityByProjectResponse) SetBody(v *GetAutoClusterEstimatedUtilityByProjectResponseBody) *GetAutoClusterEstimatedUtilityByProjectResponse {
	s.Body = v
	return s
}

func (s *GetAutoClusterEstimatedUtilityByProjectResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
