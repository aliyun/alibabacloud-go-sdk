// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iAlterPartitionStorageResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *AlterPartitionStorageResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *AlterPartitionStorageResponse
	GetStatusCode() *int32
}

type AlterPartitionStorageResponse struct {
	Headers    map[string]*string `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32             `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
}

func (s AlterPartitionStorageResponse) String() string {
	return dara.Prettify(s)
}

func (s AlterPartitionStorageResponse) GoString() string {
	return s.String()
}

func (s *AlterPartitionStorageResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *AlterPartitionStorageResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *AlterPartitionStorageResponse) SetHeaders(v map[string]*string) *AlterPartitionStorageResponse {
	s.Headers = v
	return s
}

func (s *AlterPartitionStorageResponse) SetStatusCode(v int32) *AlterPartitionStorageResponse {
	s.StatusCode = &v
	return s
}

func (s *AlterPartitionStorageResponse) Validate() error {
	return dara.Validate(s)
}
