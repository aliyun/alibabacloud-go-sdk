// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRefreshPartitionStorageResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *RefreshPartitionStorageResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *RefreshPartitionStorageResponse
	GetStatusCode() *int32
}

type RefreshPartitionStorageResponse struct {
	Headers    map[string]*string `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32             `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
}

func (s RefreshPartitionStorageResponse) String() string {
	return dara.Prettify(s)
}

func (s RefreshPartitionStorageResponse) GoString() string {
	return s.String()
}

func (s *RefreshPartitionStorageResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *RefreshPartitionStorageResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *RefreshPartitionStorageResponse) SetHeaders(v map[string]*string) *RefreshPartitionStorageResponse {
	s.Headers = v
	return s
}

func (s *RefreshPartitionStorageResponse) SetStatusCode(v int32) *RefreshPartitionStorageResponse {
	s.StatusCode = &v
	return s
}

func (s *RefreshPartitionStorageResponse) Validate() error {
	return dara.Validate(s)
}
