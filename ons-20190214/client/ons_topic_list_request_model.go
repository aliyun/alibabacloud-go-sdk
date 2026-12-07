// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iOnsTopicListRequest interface {
	dara.Model
	String() string
	GoString() string
	SetInstanceId(v string) *OnsTopicListRequest
	GetInstanceId() *string
	SetMaxResults(v int32) *OnsTopicListRequest
	GetMaxResults() *int32
	SetNextToken(v string) *OnsTopicListRequest
	GetNextToken() *string
	SetTag(v []*OnsTopicListRequestTag) *OnsTopicListRequest
	GetTag() []*OnsTopicListRequestTag
	SetTopic(v string) *OnsTopicListRequest
	GetTopic() *string
}

type OnsTopicListRequest struct {
	// The instance ID corresponding to the topic list to retrieve.
	//
	// example:
	//
	// MQ_INST_188077086902****_BXSuW61e
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	// The maximum number of entries to return on each page. Valid values: 1 to 1000. If you do not specify this parameter, all data is returned without pagination, which is compatible with legacy calls. If you specify this parameter, pagination is enabled.
	//
	// example:
	//
	// 10
	MaxResults *int32 `json:"MaxResults,omitempty" xml:"MaxResults,omitempty"`
	// The next token returned from the previous call. Do not specify this parameter for the first query. This parameter must be specified together with MaxResults. If you specify only this parameter, a parameter error is reported.
	//
	// example:
	//
	// FFmyTO70tTpLG6I3FmYAXG****
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
	// The list of tags bound to the topics. The list can contain a maximum of 20 elements.
	Tag []*OnsTopicListRequestTag `json:"Tag,omitempty" xml:"Tag,omitempty" type:"Repeated"`
	// Specifies the topic to query. If this parameter is not specified, all topics are queried.
	//
	// example:
	//
	// test
	Topic *string `json:"Topic,omitempty" xml:"Topic,omitempty"`
}

func (s OnsTopicListRequest) String() string {
	return dara.Prettify(s)
}

func (s OnsTopicListRequest) GoString() string {
	return s.String()
}

func (s *OnsTopicListRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *OnsTopicListRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *OnsTopicListRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *OnsTopicListRequest) GetTag() []*OnsTopicListRequestTag {
	return s.Tag
}

func (s *OnsTopicListRequest) GetTopic() *string {
	return s.Topic
}

func (s *OnsTopicListRequest) SetInstanceId(v string) *OnsTopicListRequest {
	s.InstanceId = &v
	return s
}

func (s *OnsTopicListRequest) SetMaxResults(v int32) *OnsTopicListRequest {
	s.MaxResults = &v
	return s
}

func (s *OnsTopicListRequest) SetNextToken(v string) *OnsTopicListRequest {
	s.NextToken = &v
	return s
}

func (s *OnsTopicListRequest) SetTag(v []*OnsTopicListRequestTag) *OnsTopicListRequest {
	s.Tag = v
	return s
}

func (s *OnsTopicListRequest) SetTopic(v string) *OnsTopicListRequest {
	s.Topic = &v
	return s
}

func (s *OnsTopicListRequest) Validate() error {
	if s.Tag != nil {
		for _, item := range s.Tag {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type OnsTopicListRequestTag struct {
	// The tag key of the topic. **Key*	- and **Value*	- must be both specified or both left empty. If both are specified, topics are filtered based on the tag. If neither is specified, all topics are queried.
	//
	// - If this parameter is specified, the value cannot be an empty string.
	//
	// - The value can be up to 128 characters in length, and cannot start with `aliyun` or `acs:`, or contain `http://` or `https://`.
	//
	// This parameter is required.
	//
	// example:
	//
	// CartService
	Key *string `json:"Key,omitempty" xml:"Key,omitempty"`
	// The tag value of the topic. **Key*	- and **Value*	- must be both specified or both left empty. If both are specified, topics are filtered based on the tag. If neither is specified, all topics are queried.
	//
	// - If this parameter is specified, the value can be an empty string.
	//
	// - The value can be up to 128 characters in length, and cannot start with `aliyun` or `acs:`, or contain `http://` or `https://`.
	//
	// This parameter is required.
	//
	// example:
	//
	// ServiceA
	Value *string `json:"Value,omitempty" xml:"Value,omitempty"`
}

func (s OnsTopicListRequestTag) String() string {
	return dara.Prettify(s)
}

func (s OnsTopicListRequestTag) GoString() string {
	return s.String()
}

func (s *OnsTopicListRequestTag) GetKey() *string {
	return s.Key
}

func (s *OnsTopicListRequestTag) GetValue() *string {
	return s.Value
}

func (s *OnsTopicListRequestTag) SetKey(v string) *OnsTopicListRequestTag {
	s.Key = &v
	return s
}

func (s *OnsTopicListRequestTag) SetValue(v string) *OnsTopicListRequestTag {
	s.Value = &v
	return s
}

func (s *OnsTopicListRequestTag) Validate() error {
	return dara.Validate(s)
}
