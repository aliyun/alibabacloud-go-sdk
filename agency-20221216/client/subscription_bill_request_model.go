// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSubscriptionBillRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBeginBillingCycle(v string) *SubscriptionBillRequest
	GetBeginBillingCycle() *string
	SetBillFormat(v string) *SubscriptionBillRequest
	GetBillFormat() *string
	SetBucketOwnerId(v int64) *SubscriptionBillRequest
	GetBucketOwnerId() *int64
	SetSubscribeBucket(v string) *SubscriptionBillRequest
	GetSubscribeBucket() *string
	SetSubscribeSegmentSize(v int32) *SubscriptionBillRequest
	GetSubscribeSegmentSize() *int32
	SetSubscribeType(v string) *SubscriptionBillRequest
	GetSubscribeType() *string
}

type SubscriptionBillRequest struct {
	// The starting month for pushing bills.
	//
	// Format: yyyy-MM.
	//
	// After the subscription succeeds, the system automatically pushes the data from the starting billing cycle to the current time. A maximum of six months of recent data (including the current month) can be pushed. If the period exceeds six months, the subscription is invalid.
	//
	// This parameter is required.
	//
	// example:
	//
	// 2022-10
	BeginBillingCycle *string `json:"BeginBillingCycle,omitempty" xml:"BeginBillingCycle,omitempty"`
	// The format of the bill file. Valid values:
	//
	// - csv
	//
	// - parquet
	//
	// If you subscribe to multiple file types, use different buckets for the subscriptions to prevent files from being overwritten.
	//
	// This parameter is required.
	//
	// example:
	//
	// csv
	BillFormat *string `json:"BillFormat,omitempty" xml:"BillFormat,omitempty"`
	// The UID of the account to which the OSS bucket for storing the files belongs.
	//
	// If the subscription is made by a partner and the files need to be pushed to the OSS bucket of a subordinate partner account, this account must be the subordinate partner account of the partner account, and the [AliyunConsumeDump2OSSRole](https://ram.console.aliyun.com/?spm=api-workbench.API%20Document.0.0.68c71e0fhmTSJp#/role/authorize?request=%7B%22Requests%22:%20%7B%22request1%22:%20%7B%22RoleName%22:%20%22AliyunConsumeDump2OSSRole%22,%20%22TemplateId%22:%20%22Dump2OSSRole%22%7D%7D,%20%22ReturnUrl%22:%20%22https:%2F%2Fusercenter2.aliyun.com%22,%20%22Service%22:%20%22Consume%22%7D) permission must be granted to the subordinate partner account.
	//
	// If the subscription is made by a partner and the files are pushed to the OSS bucket of the partner account, the [AliyunConsumeDump2OSSRole](https://ram.console.aliyun.com/?spm=api-workbench.API%20Document.0.0.68c71e0fhmTSJp#/role/authorize?request=%7B%22Requests%22:%20%7B%22request1%22:%20%7B%22RoleName%22:%20%22AliyunConsumeDump2OSSRole%22,%20%22TemplateId%22:%20%22Dump2OSSRole%22%7D%7D,%20%22ReturnUrl%22:%20%22https:%2F%2Fusercenter2.aliyun.com%22,%20%22Service%22:%20%22Consume%22%7D) permission must be granted to the partner account.
	//
	// This parameter is required.
	//
	// example:
	//
	// 5569414254138836
	BucketOwnerId *int64 `json:"BucketOwnerId,omitempty" xml:"BucketOwnerId,omitempty"`
	// The name of the OSS bucket that stores the bills.
	//
	// This parameter is required.
	//
	// example:
	//
	// bill-bucket
	SubscribeBucket *string `json:"SubscribeBucket,omitempty" xml:"SubscribeBucket,omitempty"`
	// The threshold for the number of bill data rows in a single file. If the number of rows exceeds this threshold, the data is automatically split into multiple files. The naming convention for the split files is `uid_billType_billCycle_SquenceNo_fileNo`.
	//
	// If the file names are identical except for the fileNo parameter, the files are considered to be of the same billing cycle and the same type, and are multiple files generated due to splitting.
	//
	// example:
	//
	// 100000
	SubscribeSegmentSize *int32 `json:"SubscribeSegmentSize,omitempty" xml:"SubscribeSegmentSize,omitempty"`
	// The subscription type. Valid values:
	//
	// - EndUserInstanceDaily: customer instance daily bill.
	//
	// - EndUserlnstanceMonthly: customer instance monthly bill.
	//
	// - PartnerInstanceDaily: partner instance daily bill.
	//
	// - PartnerInstanceMonthly: partner instance monthly bill.
	//
	// This parameter is required.
	//
	// example:
	//
	// PartnerInstanceMonthly
	SubscribeType *string `json:"SubscribeType,omitempty" xml:"SubscribeType,omitempty"`
}

func (s SubscriptionBillRequest) String() string {
	return dara.Prettify(s)
}

func (s SubscriptionBillRequest) GoString() string {
	return s.String()
}

func (s *SubscriptionBillRequest) GetBeginBillingCycle() *string {
	return s.BeginBillingCycle
}

func (s *SubscriptionBillRequest) GetBillFormat() *string {
	return s.BillFormat
}

func (s *SubscriptionBillRequest) GetBucketOwnerId() *int64 {
	return s.BucketOwnerId
}

func (s *SubscriptionBillRequest) GetSubscribeBucket() *string {
	return s.SubscribeBucket
}

func (s *SubscriptionBillRequest) GetSubscribeSegmentSize() *int32 {
	return s.SubscribeSegmentSize
}

func (s *SubscriptionBillRequest) GetSubscribeType() *string {
	return s.SubscribeType
}

func (s *SubscriptionBillRequest) SetBeginBillingCycle(v string) *SubscriptionBillRequest {
	s.BeginBillingCycle = &v
	return s
}

func (s *SubscriptionBillRequest) SetBillFormat(v string) *SubscriptionBillRequest {
	s.BillFormat = &v
	return s
}

func (s *SubscriptionBillRequest) SetBucketOwnerId(v int64) *SubscriptionBillRequest {
	s.BucketOwnerId = &v
	return s
}

func (s *SubscriptionBillRequest) SetSubscribeBucket(v string) *SubscriptionBillRequest {
	s.SubscribeBucket = &v
	return s
}

func (s *SubscriptionBillRequest) SetSubscribeSegmentSize(v int32) *SubscriptionBillRequest {
	s.SubscribeSegmentSize = &v
	return s
}

func (s *SubscriptionBillRequest) SetSubscribeType(v string) *SubscriptionBillRequest {
	s.SubscribeType = &v
	return s
}

func (s *SubscriptionBillRequest) Validate() error {
	return dara.Validate(s)
}
