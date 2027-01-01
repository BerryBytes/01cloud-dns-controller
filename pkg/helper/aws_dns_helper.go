package helper

import (
	"os"

	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/aws/credentials"
	"github.com/aws/aws-sdk-go/aws/session"
	"github.com/aws/aws-sdk-go/service/route53"
	"github.com/sirupsen/logrus"
)

type AwsDnsClient struct {
	AwsDnsService *route53.Route53
}

func NewAwsService() *AwsDnsClient {
	svc := &route53.Route53{}
	client := &AwsDnsClient{
		AwsDnsService: svc,
	}
	client.CreateAwsClient()
	return client
}

func (dnsClient *AwsDnsClient) CreateAwsClient() {
	ses, err := session.NewSession(&aws.Config{
		Region:      aws.String(os.Getenv("AWS_DEFAULT_REGION")),
		Credentials: credentials.NewStaticCredentials(os.Getenv("AWS_ACCESS_KEY_ID"), os.Getenv("AWS_SECRET_ACCESS_KEY"), ""),
	})
	if err != nil {
		logrus.Errorf("Could not create dns Client: %v", err)
	}
	dnsClient.AwsDnsService = route53.New(ses)
}

func (dnsClient *AwsDnsClient) CreateDnsRecord(dnsDetail *DnsDetail) {
	dnsClient.createDeleteDnsRecord(dnsDetail, "CREATE")
}

func (dnsClient *AwsDnsClient) DeleteDnsRecord(dnsDetail *DnsDetail) {
	dnsClient.createDeleteDnsRecord(dnsDetail, "DELETE")
}

func (dnsClient *AwsDnsClient) createDeleteDnsRecord(dnsDetail *DnsDetail, action string) {
	input := &route53.ChangeResourceRecordSetsInput{
		ChangeBatch: &route53.ChangeBatch{
			Changes: []*route53.Change{
				{
					Action: aws.String(action),
					ResourceRecordSet: &route53.ResourceRecordSet{
						Name: &dnsDetail.Cname,
						ResourceRecords: []*route53.ResourceRecord{
							{
								Value: &dnsDetail.Target,
							},
						},
						TTL:  aws.Int64(14400),
						Type: aws.String("CNAME"),
					},
				},
			},
		},
		HostedZoneId: aws.String(dnsDetail.Zone),
	}
	_, err := dnsClient.AwsDnsService.ChangeResourceRecordSets(input)
	logrus.Error(err)
}
