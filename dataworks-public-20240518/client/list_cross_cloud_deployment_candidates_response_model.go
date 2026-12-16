// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListCrossCloudDeploymentCandidatesResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListCrossCloudDeploymentCandidatesResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListCrossCloudDeploymentCandidatesResponse
	GetStatusCode() *int32
	SetBody(v *ListCrossCloudDeploymentCandidatesResponseBody) *ListCrossCloudDeploymentCandidatesResponse
	GetBody() *ListCrossCloudDeploymentCandidatesResponseBody
}

type ListCrossCloudDeploymentCandidatesResponse struct {
	Headers    map[string]*string                              `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                          `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListCrossCloudDeploymentCandidatesResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListCrossCloudDeploymentCandidatesResponse) String() string {
	return dara.Prettify(s)
}

func (s ListCrossCloudDeploymentCandidatesResponse) GoString() string {
	return s.String()
}

func (s *ListCrossCloudDeploymentCandidatesResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListCrossCloudDeploymentCandidatesResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListCrossCloudDeploymentCandidatesResponse) GetBody() *ListCrossCloudDeploymentCandidatesResponseBody {
	return s.Body
}

func (s *ListCrossCloudDeploymentCandidatesResponse) SetHeaders(v map[string]*string) *ListCrossCloudDeploymentCandidatesResponse {
	s.Headers = v
	return s
}

func (s *ListCrossCloudDeploymentCandidatesResponse) SetStatusCode(v int32) *ListCrossCloudDeploymentCandidatesResponse {
	s.StatusCode = &v
	return s
}

func (s *ListCrossCloudDeploymentCandidatesResponse) SetBody(v *ListCrossCloudDeploymentCandidatesResponseBody) *ListCrossCloudDeploymentCandidatesResponse {
	s.Body = v
	return s
}

func (s *ListCrossCloudDeploymentCandidatesResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
