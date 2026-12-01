// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyCloudDriveServiceResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *ModifyCloudDriveServiceResponseBody
	GetRequestId() *string
}

type ModifyCloudDriveServiceResponseBody struct {
	// The request ID.
	//
	// example:
	//
	// A09E3A5F-2EEF-5FEA-ADFD-E166933653F1
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s ModifyCloudDriveServiceResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ModifyCloudDriveServiceResponseBody) GoString() string {
	return s.String()
}

func (s *ModifyCloudDriveServiceResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ModifyCloudDriveServiceResponseBody) SetRequestId(v string) *ModifyCloudDriveServiceResponseBody {
	s.RequestId = &v
	return s
}

func (s *ModifyCloudDriveServiceResponseBody) Validate() error {
	return dara.Validate(s)
}
