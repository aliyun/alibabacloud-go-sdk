// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRemoveCommonBandwidthPackageIpsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *RemoveCommonBandwidthPackageIpsResponseBody
	GetRequestId() *string
}

type RemoveCommonBandwidthPackageIpsResponseBody struct {
	// The ID of the request.
	//
	// example:
	//
	// 54B48E3D-DF70-471B-AA93-08E683A1B45
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s RemoveCommonBandwidthPackageIpsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s RemoveCommonBandwidthPackageIpsResponseBody) GoString() string {
	return s.String()
}

func (s *RemoveCommonBandwidthPackageIpsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *RemoveCommonBandwidthPackageIpsResponseBody) SetRequestId(v string) *RemoveCommonBandwidthPackageIpsResponseBody {
	s.RequestId = &v
	return s
}

func (s *RemoveCommonBandwidthPackageIpsResponseBody) Validate() error {
	return dara.Validate(s)
}
