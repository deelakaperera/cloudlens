package aws

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/ec2"
	"github.com/aws/aws-sdk-go-v2/service/ec2/types"
	"github.com/one2nc/cloudlens/internal/config"
	"github.com/rs/zerolog/log"
)

func GetInstances(cfg aws.Config) ([]EC2Resp, error) {
	var ec2Info []EC2Resp
	ec2Client := ec2.NewFromConfig(cfg)
	resultec2, err := ec2Client.DescribeInstances(context.TODO(), nil)
	if err != nil {
		log.Info().Msg(fmt.Sprintf("Error fetching instances: %v", err))
		return nil, err
	}

	// Iterate through the instances and print their ID and state
	for _, reservation := range resultec2.Reservations {
		for _, instance := range reservation.Instances {
			launchTime := instance.LaunchTime
			localZone, err := config.GetLocalTimeZone() // Empty string loads the local timezone
			if err != nil {
				fmt.Println("Error loading local timezone:", err)
				return nil, err
			}
			loc, _ := time.LoadLocation(localZone)
			IST := launchTime.In(loc)

			tags := map[string]string{}
			for key := range instance.Tags {
				tags[*instance.Tags[key].Key] = *instance.Tags[key].Value
			}

			ec2Resp := &EC2Resp{
				Name:             tags["Name"],
				InstanceId:       *instance.InstanceId,
				InstanceType:     string(instance.InstanceType),
				AvailabilityZone: *instance.Placement.AvailabilityZone,
				InstanceState:    string(instance.State.Name),
				PublicDNS:        *instance.PublicDnsName,
				MonitoringState:  string(instance.Monitoring.State),
				LaunchTime:       IST.Format("Mon Jan _2 15:04:05 2006")}
			ec2Info = append(ec2Info, *ec2Resp)
		}
	}
	return ec2Info, nil
}

func GetSingleInstance(cfg aws.Config, insId string) string {
	ec2Client := ec2.NewFromConfig(cfg)
	result, err := ec2Client.DescribeInstances(context.Background(), &ec2.DescribeInstancesInput{
		InstanceIds: []string{insId},
	})
	if err != nil {
		log.Info().Msg(fmt.Sprintf("Error fetching instance with id: %s, err: %v", insId, err))
		return ""
	}
	r, _ := json.MarshalIndent(result, "", " ")
	return string(r)
}

func GetSecGrps(cfg aws.Config) ([]SGResp, error) {
	var sgInfo []SGResp
	ec2Client := ec2.NewFromConfig(cfg)
	result, err := ec2Client.DescribeSecurityGroups(context.Background(), &ec2.DescribeSecurityGroupsInput{})
	if err != nil {
		panic("failed to describe security groups, " + err.Error())
	}

	for _, sg := range result.SecurityGroups {
		sgResp := &SGResp{
			GroupId:     *sg.GroupId,
			GroupName:   *sg.GroupName,
			Description: *sg.Description,
			OwnerId:     *sg.OwnerId,
			VpcId:       *sg.VpcId,
		}
		sgInfo = append(sgInfo, *sgResp)
	}
	return sgInfo, nil
}

func GetSingleSecGrp(cfg aws.Config, sgId string) string {
	ec2Serv := *ec2.NewFromConfig(cfg)
	result, err := ec2Serv.DescribeSecurityGroups(context.Background(), &ec2.DescribeSecurityGroupsInput{
		GroupIds: []string{sgId},
	})
	if err != nil {
		log.Info().Msg(fmt.Sprintf("Error in fetching Security Group: %s err: %v ", sgId, err))
		return ""
	}
	r, _ := json.MarshalIndent(result, "", " ")
	return string(r)
}

func GetVolumes(cfg aws.Config) ([]EBSResp, error) {
	var volumes []EBSResp
	ec2Client := ec2.NewFromConfig(cfg)
	result, err := ec2Client.DescribeVolumes(context.Background(), &ec2.DescribeVolumesInput{})
	if err != nil {
		log.Info().Msg(fmt.Sprintf("Error in fetching Volumes. err: %v", err))
		return nil, err
	}
	for _, v := range result.Volumes {
		launchTime := v.CreateTime
		localZone, err := config.GetLocalTimeZone() // Empty string loads the local timezone
		if err != nil {
			fmt.Println("Error loading local timezone:", err)
			return nil, err
		}
		loc, _ := time.LoadLocation(localZone)
		IST := launchTime.In(loc)
		IST.Format("Mon Jan _2 15:04:05 2006")
		volume := EBSResp{
			VolumeId:         *v.VolumeId,
			Size:             strconv.Itoa(int(*v.Size)) + " GB",
			VolumeType:       string(v.VolumeType),
			State:            string(v.State),
			AvailabilityZone: *v.AvailabilityZone,
			Snapshot:         *v.SnapshotId,
			CreationTime:     IST.String(),
		}
		volumes = append(volumes, volume)
	}
	return volumes, nil
}

func GetSingleVolume(cfg aws.Config, vId string) string {
	ec2Client := ec2.NewFromConfig(cfg)
	result, err := ec2Client.DescribeVolumes(context.Background(), &ec2.DescribeVolumesInput{
		VolumeIds: []string{vId},
	})
	if err != nil {
		log.Info().Msg(fmt.Sprintf("Error in fetching Volume: %s err: %v", vId, err))
	}
	volString, err := json.MarshalIndent(result.Volumes[0], "", " ")
	return string(volString)
}

/*
Snapshots are region specific
Localstack does have default snapshots, so we can see some of the snapshots that we never created
*/
func GetSnapshots(cfg aws.Config) []Snapshot {
	ec2Client := ec2.NewFromConfig(cfg)
	result, err := ec2Client.DescribeSnapshots(context.Background(), &ec2.DescribeSnapshotsInput{})
	if err != nil {
		log.Info().Msg(fmt.Sprintf("Error in fetching Snapshots, err: %v", err))
		return nil
	}
	var snapshots []Snapshot
	for _, s := range result.Snapshots {
		launchTime := s.StartTime
		localZone, err := config.GetLocalTimeZone() // Empty string loads the local timezone
		if err != nil {
			fmt.Println("Error loading local timezone:", err)
			return nil
		}
		loc, _ := time.LoadLocation(localZone)
		IST := launchTime.In(loc)
		IST.Format("Mon Jan _2 15:04:05 2006")
		snapshot := Snapshot{
			SnapshotId: *s.SnapshotId,
			OwnerId:    *s.OwnerId,
			VolumeId:   *s.VolumeId,
			VolumeSize: strconv.Itoa(int(*s.VolumeSize)),
			StartTime:  IST.String(),
			State:      string(s.State),
		}
		snapshots = append(snapshots, snapshot)
	}
	return snapshots
}

func GetSingleSnapshot(cfg aws.Config, sId string) string {
	ec2Serv := ec2.NewFromConfig(cfg)
	result, err := ec2Serv.DescribeSnapshots(context.Background(), &ec2.DescribeSnapshotsInput{
		SnapshotIds: []string{sId},
	})
	if err != nil {
		log.Info().Msg(fmt.Sprintf("Error in fetching Snapshot: %s err: %v", sId, err))
	}
	snapshotString, err := json.MarshalIndent(result.Snapshots[0], "", " ")
	return string(snapshotString)
}

/*
	AMIs are region specific
	Localstack does have default some AMIs, so we can see some of the AMIs that we never created
*/

func GetAMIs(cfg aws.Config) []ImageResp {
	ec2Serv := ec2.NewFromConfig(cfg)
	result, err := ec2Serv.DescribeImages(context.Background(), &ec2.DescribeImagesInput{})
	if err != nil {
		log.Info().Msg(fmt.Sprintf("Error in fetching AMIs, err: %v", err))
		return nil
	}
	var images []ImageResp
	for _, i := range result.Images {
		image := ImageResp{
			ImageId:       *i.ImageId,
			OwnerId:       *i.OwnerId,
			ImageLocation: *i.ImageLocation,
			Name:          *i.Name,
			ImageType:     string(i.ImageType),
		}
		images = append(images, image)
	}
	return images
}

func GetSingleAMI(cfg aws.Config, amiId string) string {
	ec2Serv := ec2.NewFromConfig(cfg)
	result, err := ec2Serv.DescribeImages(context.Background(), &ec2.DescribeImagesInput{
		ImageIds: []string{amiId},
	})
	if err != nil {
		log.Info().Msg(fmt.Sprintf("Error in fetching AMI: %s err: %v ", amiId, err))
	}
	volString, err := json.MarshalIndent(result.Images[0], "", " ")
	return string(volString)
}

func GetVPCs(cfg aws.Config) []VpcResp {
	ec2Serv := ec2.NewFromConfig(cfg)
	result, err := ec2Serv.DescribeVpcs(context.Background(), &ec2.DescribeVpcsInput{})
	if err != nil {
		log.Info().Msg(fmt.Sprintf("Error in fetching VPCs. err: %v ", err))
		return nil
	}
	var vpcs []VpcResp
	for _, v := range result.Vpcs {
		vpc := VpcResp{
			VpcId:           aws.ToString(v.VpcId),
			Name:            NameTag(v.Tags),
			OwnerId:         aws.ToString(v.OwnerId),
			CidrBlock:       aws.ToString(v.CidrBlock),
			InstanceTenancy: string(v.InstanceTenancy),
			State:           string(v.State),
		}
		vpcs = append(vpcs, vpc)
	}
	return vpcs
}

func GetSingleVPC(cfg aws.Config, vpcId string) string {
	ec2Serv := ec2.NewFromConfig(cfg)
	result, err := ec2Serv.DescribeVpcs(context.Background(), &ec2.DescribeVpcsInput{
		VpcIds: []string{vpcId},
	})
	if err != nil {
		log.Info().Msg(fmt.Sprintf("Error in fetching VPC: %s, err: %v", vpcId, err))
		return ""
	}
	vpcString, err := json.MarshalIndent(result.Vpcs[0], "", " ")
	return string(vpcString)
}

// GetSubnets lists the subnets in the region. A non-empty vpcId limits the
// list to that VPC; an empty one lists every subnet.
func GetSubnets(cfg aws.Config, vpcId string) []SubnetResp {
	ec2Serv := ec2.NewFromConfig(cfg)
	input := &ec2.DescribeSubnetsInput{}
	if vpcId != "" {
		input.Filters = []types.Filter{
			{
				Name:   aws.String("vpc-id"),
				Values: []string{vpcId},
			},
		}
	}
	var subnets []SubnetResp
	paginator := ec2.NewDescribeSubnetsPaginator(ec2Serv, input)
	for paginator.HasMorePages() {
		page, err := paginator.NextPage(context.Background())
		if err != nil {
			log.Info().Msg(fmt.Sprintf("Error in fetching Subnets. err: %v", err))
			return subnets
		}
		for _, s := range page.Subnets {
			subnets = append(subnets, SubnetResp{
				SubnetId:         aws.ToString(s.SubnetId),
				Name:             NameTag(s.Tags),
				VpcId:            aws.ToString(s.VpcId),
				OwnerId:          aws.ToString(s.OwnerId),
				CidrBlock:        aws.ToString(s.CidrBlock),
				AvailabilityZone: aws.ToString(s.AvailabilityZone),
				State:            string(s.State),
			})
		}
	}
	return subnets
}

func GetSingleSubnet(cfg aws.Config, sId string) string {
	ec2Serv := ec2.NewFromConfig(cfg)
	result, err := ec2Serv.DescribeSubnets(context.Background(), &ec2.DescribeSubnetsInput{
		SubnetIds: []string{sId},
	})
	if err != nil {
		log.Info().Msg(fmt.Sprintf("Error in fetching Subnet: %s, err: %v", sId, err))
		return ""
	}
	if len(result.Subnets) == 0 {
		log.Info().Msg(fmt.Sprintf("Subnet not found: %s", sId))
		return ""
	}
	subnetString, err := json.MarshalIndent(result.Subnets[0], "", " ")
	return string(subnetString)
}
