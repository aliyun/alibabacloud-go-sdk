// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDataDisasterRecoveriesAzStatusDetailValue interface {
	dara.Model
	String() string
	GoString() string
	SetStorageAzStatus(v string) *DataDisasterRecoveriesAzStatusDetailValue
	GetStorageAzStatus() *string
	SetComputeAzStatus(v string) *DataDisasterRecoveriesAzStatusDetailValue
	GetComputeAzStatus() *string
}

type DataDisasterRecoveriesAzStatusDetailValue struct {
	// The storage disaster recovery status. The valid values are the same as those of drStatus.
	//
	// example:
	//
	// inuse
	StorageAzStatus *string `json:"storageAzStatus,omitempty" xml:"storageAzStatus,omitempty"`
	// The compute disaster recovery status. The value is inuse for the source zone and reserved for the secondary zone. This parameter is empty if no matching compute disaster recovery configuration exists.
	//
	// example:
	//
	// inuse
	ComputeAzStatus *string `json:"computeAzStatus,omitempty" xml:"computeAzStatus,omitempty"`
}

func (s DataDisasterRecoveriesAzStatusDetailValue) String() string {
	return dara.Prettify(s)
}

func (s DataDisasterRecoveriesAzStatusDetailValue) GoString() string {
	return s.String()
}

func (s *DataDisasterRecoveriesAzStatusDetailValue) GetStorageAzStatus() *string {
	return s.StorageAzStatus
}

func (s *DataDisasterRecoveriesAzStatusDetailValue) GetComputeAzStatus() *string {
	return s.ComputeAzStatus
}

func (s *DataDisasterRecoveriesAzStatusDetailValue) SetStorageAzStatus(v string) *DataDisasterRecoveriesAzStatusDetailValue {
	s.StorageAzStatus = &v
	return s
}

func (s *DataDisasterRecoveriesAzStatusDetailValue) SetComputeAzStatus(v string) *DataDisasterRecoveriesAzStatusDetailValue {
	s.ComputeAzStatus = &v
	return s
}

func (s *DataDisasterRecoveriesAzStatusDetailValue) Validate() error {
	return dara.Validate(s)
}
