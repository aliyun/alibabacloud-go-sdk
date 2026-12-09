// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeDynamicSettingsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *DescribeDynamicSettingsResponseBody
	GetRequestId() *string
	SetResult(v string) *DescribeDynamicSettingsResponseBody
	GetResult() *string
}

type DescribeDynamicSettingsResponseBody struct {
	// The ID of the request.
	//
	// example:
	//
	// 5FFD9ED4-C2EC-4E89-B22B-1ACB6FE1****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The dynamic configurations of the instance, including the persistent and transient configuration items.
	//
	// example:
	//
	// {"persistent":{"action.auto_create_index":"true"},"transient":{}}
	Result *string `json:"Result,omitempty" xml:"Result,omitempty"`
}

func (s DescribeDynamicSettingsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeDynamicSettingsResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeDynamicSettingsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeDynamicSettingsResponseBody) GetResult() *string {
	return s.Result
}

func (s *DescribeDynamicSettingsResponseBody) SetRequestId(v string) *DescribeDynamicSettingsResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeDynamicSettingsResponseBody) SetResult(v string) *DescribeDynamicSettingsResponseBody {
	s.Result = &v
	return s
}

func (s *DescribeDynamicSettingsResponseBody) Validate() error {
	return dara.Validate(s)
}
