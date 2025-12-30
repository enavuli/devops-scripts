package devops

import (
	"fmt"
	"os"
	"strings"

	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/aws/session"
	"github.com/aws/aws-sdk-go/service/ec2"
)

// GetEC2Instances returns a list of EC2 instances based on the provided filters.
func GetEC2Instances(sess *session.Session, filters map[string]string) ([]*ec2.Instance, error) {
	ec2Svc := ec2.New(sess)
	params := &ec2.DescribeInstancesInput{
		Filters: []*ec2.Filter{},
	}

	for k, v := range filters {
		params.Filters = append(params.Filters, &ec2.Filter{
			Name: aws.String(k),
			Values: []*string{
				aws.String(v),
			},
		})
	}

	res, err := ec2Svc.DescribeInstances(params)
	if err!= nil {
		return nil, err
	}

	var instances []*ec2.Instance
	for _, reservation := range res.Reservations {
		instances = append(instances, reservation.Instances...)
	}

	return instances, nil
}

// GetEC2Instance returns a single EC2 instance based on the provided ID.
func GetEC2Instance(sess *session.Session, instanceID string) (*ec2.Instance, error) {
	ec2Svc := ec2.New(sess)
	params := &ec2.DescribeInstancesInput{
		InstanceIds: []*string{
			aws.String(instanceID),
		},
	}

	res, err := ec2Svc.DescribeInstances(params)
	if err!= nil {
		return nil, err
	}

	if len(res.Reservations) == 0 {
		return nil, fmt.Errorf("EC2 instance %s not found", instanceID)
	}

	return res.Reservations[0].Instances[0], nil
}

// GetAWSRegion returns the current AWS region.
func GetAWSRegion() string {
	if os.Getenv("AWS_REGION")!= "" {
		return os.Getenv("AWS_REGION")
	}
	return os.Getenv("AWS_DEFAULT_REGION")
}

// ValidateSSHKey validates the provided SSH key.
func ValidateSSHKey(sshKey string) error {
	if strings.TrimSpace(sshKey) == "" {
		return fmt.Errorf("SSH key cannot be empty")
	}
	return nil
}