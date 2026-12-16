// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListCrossCloudExportPipelineRunItemsResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListCrossCloudExportPipelineRunItemsResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListCrossCloudExportPipelineRunItemsResponse
	GetStatusCode() *int32
	SetBody(v *ListCrossCloudExportPipelineRunItemsResponseBody) *ListCrossCloudExportPipelineRunItemsResponse
	GetBody() *ListCrossCloudExportPipelineRunItemsResponseBody
}

type ListCrossCloudExportPipelineRunItemsResponse struct {
	Headers    map[string]*string                                `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                            `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListCrossCloudExportPipelineRunItemsResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListCrossCloudExportPipelineRunItemsResponse) String() string {
	return dara.Prettify(s)
}

func (s ListCrossCloudExportPipelineRunItemsResponse) GoString() string {
	return s.String()
}

func (s *ListCrossCloudExportPipelineRunItemsResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListCrossCloudExportPipelineRunItemsResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListCrossCloudExportPipelineRunItemsResponse) GetBody() *ListCrossCloudExportPipelineRunItemsResponseBody {
	return s.Body
}

func (s *ListCrossCloudExportPipelineRunItemsResponse) SetHeaders(v map[string]*string) *ListCrossCloudExportPipelineRunItemsResponse {
	s.Headers = v
	return s
}

func (s *ListCrossCloudExportPipelineRunItemsResponse) SetStatusCode(v int32) *ListCrossCloudExportPipelineRunItemsResponse {
	s.StatusCode = &v
	return s
}

func (s *ListCrossCloudExportPipelineRunItemsResponse) SetBody(v *ListCrossCloudExportPipelineRunItemsResponseBody) *ListCrossCloudExportPipelineRunItemsResponse {
	s.Body = v
	return s
}

func (s *ListCrossCloudExportPipelineRunItemsResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
