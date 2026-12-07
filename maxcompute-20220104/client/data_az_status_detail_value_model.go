// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDataAzStatusDetailValue interface {
	dara.Model
	String() string
	GoString() string
	SetStorageAzStatus(v string) *DataAzStatusDetailValue
	GetStorageAzStatus() *string
	SetComputeAzStatus(v string) *DataAzStatusDetailValue
	GetComputeAzStatus() *string
}

type DataAzStatusDetailValue struct {
	// The storage disaster recovery status of the zone. The valid values are the same as those of drStatus.
	//
	// example:
	//
	// inuse
	StorageAzStatus *string `json:"storageAzStatus,omitempty" xml:"storageAzStatus,omitempty"`
	// The compute disaster recovery status of the zone. If the status is enabled, inuse is returned. Otherwise, this field is empty.
	//
	// example:
	//
	// inuse
	ComputeAzStatus *string `json:"computeAzStatus,omitempty" xml:"computeAzStatus,omitempty"`
}

func (s DataAzStatusDetailValue) String() string {
	return dara.Prettify(s)
}

func (s DataAzStatusDetailValue) GoString() string {
	return s.String()
}

func (s *DataAzStatusDetailValue) GetStorageAzStatus() *string {
	return s.StorageAzStatus
}

func (s *DataAzStatusDetailValue) GetComputeAzStatus() *string {
	return s.ComputeAzStatus
}

func (s *DataAzStatusDetailValue) SetStorageAzStatus(v string) *DataAzStatusDetailValue {
	s.StorageAzStatus = &v
	return s
}

func (s *DataAzStatusDetailValue) SetComputeAzStatus(v string) *DataAzStatusDetailValue {
	s.ComputeAzStatus = &v
	return s
}

func (s *DataAzStatusDetailValue) Validate() error {
	return dara.Validate(s)
}
