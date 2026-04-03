package helper

import (
	"context"
	"os"

	"github.com/cloudflare/cloudflare-go"
	"github.com/sirupsen/logrus"
)

type CloudFlareDnsClient struct {
	CloudFlareDnsService *cloudflare.API
}

func (dnsClient *CloudFlareDnsClient) CreateDnsRecord(dnsDetail *DnsDetail) {
	if dnsClient == nil || dnsClient.CloudFlareDnsService == nil {
		logrus.Error("CreateDnsRecord: Cloudflare dns client is nil, check CLOUDFLARE_API_TOKEN")
		return
	}

	ctx := context.Background()

	zoneID, err := dnsClient.CloudFlareDnsService.ZoneIDByName(dnsDetail.Zone)
	if err != nil {
		logrus.Errorf("CreateDnsRecord: failed to get zone ID for %q: %v", dnsDetail.Zone, err)
		return
	}

	rc := cloudflare.ZoneIdentifier(zoneID)

	// check if record already exists
	listParams := cloudflare.ListDNSRecordsParams{
		Name: dnsDetail.Cname,
		Type: dnsDetail.Type,
	}
	existing, _, err := dnsClient.CloudFlareDnsService.ListDNSRecords(ctx, rc, listParams)
	if err != nil {
		logrus.Errorf("CreateDnsRecord: failed to check existing records cname:%q : %v", dnsDetail.Cname, err)
		return
	}
	if len(existing) > 0 {
		logrus.Infof("CreateDnsRecord: record already exists cname:%s, skipping", dnsDetail.Cname)
		return
	}

	params := cloudflare.CreateDNSRecordParams{
		Name:    dnsDetail.Cname,
		Type:    dnsDetail.Type,
		TTL:     14400,
		Content: dnsDetail.Target,
	}

	result, err := dnsClient.CloudFlareDnsService.CreateDNSRecord(ctx, rc, params)
	if err != nil {
		logrus.Errorf("CreateDnsRecord: failed to create record cname:%q target:%q zone:%q : %v",
			dnsDetail.Cname, dnsDetail.Target, dnsDetail.Zone, err)
		return
	}

	logrus.Infof("CreateDnsRecord: successfully created record id:%s cname:%s target:%s",
		result.ID, result.Name, result.Content)
}

func (dnsClient *CloudFlareDnsClient) DeleteDnsRecord(dnsDetail *DnsDetail) {
	if dnsClient == nil || dnsClient.CloudFlareDnsService == nil {
		logrus.Error("DeleteDnsRecord: Cloudflare dns client is nil, check CLOUDFLARE_API_TOKEN")
		return
	}

	ctx := context.Background()

	zoneID, err := dnsClient.CloudFlareDnsService.ZoneIDByName(dnsDetail.Zone)
	if err != nil {
		logrus.Errorf("DeleteDnsRecord: failed to get zone ID for %q: %v", dnsDetail.Zone, err)
		return
	}

	rc := cloudflare.ZoneIdentifier(zoneID)

	listParams := cloudflare.ListDNSRecordsParams{
		Name:    dnsDetail.Cname,
		Type:    dnsDetail.Type,
		Content: dnsDetail.Target,
	}

	records, _, err := dnsClient.CloudFlareDnsService.ListDNSRecords(ctx, rc, listParams)
	if err != nil {
		logrus.Errorf("DeleteDnsRecord: failed to list records cname:%q zone:%q : %v",
			dnsDetail.Cname, dnsDetail.Zone, err)
		return
	}

	if len(records) == 0 {
		logrus.Warnf("DeleteDnsRecord: no records found for cname:%q target:%q zone:%q, skipping",
			dnsDetail.Cname, dnsDetail.Target, dnsDetail.Zone)
		return
	}

	for _, record := range records {
		err = dnsClient.CloudFlareDnsService.DeleteDNSRecord(ctx, rc, record.ID)
		if err != nil {
			logrus.Errorf("DeleteDnsRecord: failed to delete record id:%s cname:%q : %v",
				record.ID, record.Name, err)
			continue
		}
		logrus.Infof("DeleteDnsRecord: successfully deleted record id:%s cname:%s",
			record.ID, record.Name)
	}
}

func NewCloudFlareService() *CloudFlareDnsClient {
	client := &CloudFlareDnsClient{}

	apiToken := os.Getenv("CLOUDFLARE_API_TOKEN")
	if apiToken == "" {
		logrus.Error("NewCloudFlareService: CLOUDFLARE_API_TOKEN is required")
		return nil
	}

	client.CreateDnsClient(apiToken)

	if client.CloudFlareDnsService == nil {
		logrus.Error("NewCloudFlareService: failed to initialize Cloudflare client")
		return nil
	}

	return client
}

func (dnsClient *CloudFlareDnsClient) CreateDnsClient(apiToken string) {
	var err error
	dnsClient.CloudFlareDnsService, err = cloudflare.NewWithAPIToken(apiToken)
	if err != nil {
		logrus.Errorf("CreateDnsClient: could not create Cloudflare client: %v", err)
		dnsClient.CloudFlareDnsService = nil
	}
}
