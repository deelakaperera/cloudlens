---
description: k9s like CLI for AWS and GCP
---

# 👋 Cloudlens

![](<.gitbook/assets/cloudlens (2).png>)

## Terminal-ate Your Cloud Worries!

AWS and GCP Console in your terminal! well, almost. Explore AWS and GCP services like EC2, S3, IAM, VPC, VM, Storage  etc. from your terminal. If you like k9s for Kubernetes, you'll love cloudlens.

### Got 2 minutes? Check out a video overview of cloudlens:

{% embed url="https://drive.google.com/file/d/1Nc-b4g8F9F7V1ARi6LFo0vglbqKLOGZQ/view?usp=share_link" %}

### Getting set up

<details>

<summary>Install</summary>

```
brew install one2nc/cloudlens/cloudlens
```

</details>

<details>

<summary>Run</summary>

```
cloudlens
```

</details>

### AWS Features

| Services                            | Description                                                           | Alias   |
| ----------------------------------- | --------------------------------------------------------------------- | ------- |
| [S3](./#s3)                         | View all S3 buckets and their contents                                | `s3`    |
| [EC2](./#ec2)                       | view all instances and their associated metadata, including JSON data | `ec2`   |
| [EC2 Snapshot](./#ec2-snapshot)     | view a list of all EC2 snapshots                                      | `ec2:s` |
| [EC2 Image](./#ec2-image)           | See a list of all EC2 images                                          | `ec2:i` |
| [ECS Clusters](./#ecs-clusters)     | View all ECS Clusters                                                 | `ecs:c` |
| [VPC](./#vpc)                       | view all  VPC's, their associated subnets and metadata, including JSON data | `vpc`   |
| [Security Group](./#security-group) | Security Groups and their associated metadata                         | `sg`    |
| [IAM users](./#iam-users)           | view all IAM users and their associated metadata                      | `iam:u` |
| [IAM Groups](./#iam-group)          | view all IAM users groups, their users and policies                   | `iam:g` |
| [IAM Roles](./#iam-roles)           | view all IAM Roles, what they allow and their details                 | `iam:r` |
| [IAM Policies](./#iam-policies)     | view managed and inline IAM policies, their documents and details     | `iam:p` |
| [EBS](./#ebs)                       | View all available EBS volumes                                        | `ebs`   |
| [SQS](./#sqs)                       | view a list of all SQS queues                                         | `sqs`   |
| [Lambda](./#lambda)                 | view a list of all Lambda functions                                   | `lamda` |
| [Amazon MQ](./#amazon-mq)           | view Amazon MQ brokers and copy their web console URL                 | `mq`    |
| [RDS](./#rds)                       | view RDS DB instances, Aurora cluster members included                | `rds`   |
| [RDS backups](./#rds-backups)       | view RDS DB snapshots and DB cluster snapshots                        | `rds:b` |
| [CloudFront](./#cloudfront)         | view CloudFront (CDN) distributions and copy their domain name        | `cloudfront` |
| [EKS](./#eks)                       | view EKS clusters                                                     | `eks`   |
| [EKS node groups](./#eks-node-groups) | view EKS managed node groups (compute)                              | `eks:n` |

### GCP Features

| Services                            | Description                                                           | Alias   |
| ----------------------------------- | --------------------------------------------------------------------- | ------- |
| [Storage](./#storage)                         | View all storage buckets and their contents                                | `storage`    |
| [VM](./#vm)                       | view all instances and their associated metadata, including JSON data | `vm`   |
| [VM Snapshot](./#vm-snapshot)     | view a list of all VM snapshots                                      | `vm:S` |
| [VM Image](./#vm-image)           | See a list of all VM images                                          | `vm:I` |
| [Disk](./#disk)                       | View all available disks                                         | `disk`   |

### Prompt

To view the input prompt, press the  :  key. From there, you can try different commands to access and view various services.You can use the tab key or the right arrow key for autocomplete to make entering commands faster and easier.

<figure><img src=".gitbook/assets/image (4).png" alt="Prompt"><figcaption><p>Prompt</p></figcaption></figure>

### Help

To access the Help Page, press the "?" key while on the prompt. This will display all available commands and services for you to view.

<figure><img src=".gitbook/assets/image (1).png" alt="Help Page"><figcaption><p>Help Page</p></figcaption></figure>

### Resources Tab

The resources window located in the top right corner of the terminal provides you with all the necessary commands to browse for a specific service.

<figure><img src=".gitbook/assets/image (10).png" alt="Resources Tab"><figcaption><p>Resources Tab</p></figcaption></figure>

### Dropdowns

You can switch between the dropdown options using the tab button.

<figure><img src=".gitbook/assets/image (28).png" alt="Dropdowns"><figcaption><p>Dropdowns</p></figcaption></figure>

## AWS Resources

### S3

To view the <mark style="color:orange;">S3</mark> page, use the command `s3` in your prompt. Pressing enter will display all the available buckets, folders, and files. You can use the escape key to go back to the previous page.. Additionally, you can download a CSV file using the `z` command.

<figure><img src=".gitbook/assets/image (30).png" alt="S3 Page"><figcaption><p>S3 Page</p></figcaption></figure>

<figure><img src=".gitbook/assets/image (22).png" alt="S3 Details Page"><figcaption><p>S3 Details Page</p></figcaption></figure>

### EC2

To view the <mark style="color:purple;">EC2</mark> page, enter the command `ec2` in your prompt. Pressing enter will display all available instances. To view specific details about an instance, select it and press enter to display its details (press `j` to switch to the raw JSON and back). You can use the escape key to navigate back to the previous page. Additionally, you can download a CSV file by using the `z` command.

<figure><img src=".gitbook/assets/image (7).png" alt="EC2 Page"><figcaption><p>EC2 Page</p></figcaption></figure>

<figure><img src=".gitbook/assets/image (32).png" alt="EC2 Details Page"><figcaption><p>EC2 Details Page</p></figcaption></figure>

### EC2 Snapshot

To access the <mark style="color:blue;">EC2 snapshots</mark> page, enter `ec2:s` in your prompt and press Enter. This will display a list of all available snapshots. Select a snapshot to view its details, then press Enter again. To return to the previous page, press the Escape key.

<figure><img src=".gitbook/assets/image (24).png" alt="EC2 Snapshot Page"><figcaption><p>EC2 Snapshot Page</p></figcaption></figure>

<figure><img src=".gitbook/assets/image (5).png" alt="EC2 Snapshot Details Page"><figcaption><p>EC2 Snapshot Details Page</p></figcaption></figure>

### EC2 Image

To access the <mark style="color:blue;">EC2 image</mark> page, enter `ec2:i` in your prompt and press Enter. This will display a list of all available images. Select an image to view its details, then press Enter again. To return to the previous page, press the Escape key.

<figure><img src=".gitbook/assets/image (3).png" alt="EC2 Image Page"><figcaption><p>EC2 Image Page</p></figcaption></figure>

<figure><img src=".gitbook/assets/image (21).png" alt="EC2 Image Details Page"><figcaption><p>EC2 Image Details Page</p></figcaption></figure>

### ECS Clusters

To acess the <mark style="color:blue;">ECS Clusters</mark> page, enter `ecs:c`  in your prompt and press Enter. This will display a list of all deployed Clusetrs.

<figure><img src=".gitbook/assets/ecs-cluster.png" alt="ECS Cluster Page"><figcaption><p>ECS Cluster Page</p></figcaption></figure>

From the ECS cluster page, you can navigate down through various layers:

- **Clusters**: Get an overview of available clusters.
- **Services**: Explore services associated with each cluster.
- **Tasks**: View individual tasks running within these services.
- **Containers**: Access detailed information about specific containers.


### VPC

To access the <mark style="color:green;">VPC</mark> management functionality, type `vpc` in the command prompt to display a list of available VPCs. The `Subnets` column shows how many subnets each VPC has (it is empty when the subnets cannot be listed). Selecting a specific VPC and pressing enter will show its details, including an **Associated Subnets** table with the ID, name, IPv4 CIDR (and IPv6 CIDR when there is one), availability zone, state, available IPs and public IPv4 auto-assign setting of each subnet in the VPC. Press `j` to switch to the raw JSON and back: the JSON holds the VPC fields followed by `AssociatedSubnets`, the full subnet objects (and `AssociatedSubnetsError` if the subnets could not be listed; the VPC details are still shown). You can open the VPC's subnets as a list by using the  `s` command and navigate back to the previous page by pressing the escape key. Additionally, you can download a CSV file using the `z` command.

<figure><img src=".gitbook/assets/image (27).png" alt="VPC Page"><figcaption><p>VPC Page</p></figcaption></figure>

<figure><img src=".gitbook/assets/image (13).png" alt="VPC Details Page"><figcaption><p>VPC Details Page</p></figcaption></figure>

### Security Group

To access the <mark style="color:blue;">security group</mark> management functionality, enter `sg` in the command prompt to display a list of available security groups. Selecting a specific security group and pressing enter will display its details, with the inbound and outbound rules as tables (press `j` to switch to the raw JSON and back). To go back to the previous page, press the escape key. You can also download a CSV file using the `z` command.

<figure><img src=".gitbook/assets/image (16).png" alt="Security Group Page"><figcaption><p>Security Group Page</p></figcaption></figure>

<figure><img src=".gitbook/assets/image (2).png" alt="Security Group Details Page"><figcaption><p>Security Group Details Page</p></figcaption></figure>

### IAM Users

To view <mark style="color:yellow;">IAM users</mark>, enter `iam:u` in the command prompt to display a list of users. Selecting a specific user and pressing `Shift+P` will display the managed policies attached to them; there, Enter shows the document of a policy and `d` its details. To go back to the previous page, press the escape key. You can also download a CSV file using the `z` command.

<figure><img src=".gitbook/assets/image (14).png" alt="IAM Users"><figcaption><p>IAM Users</p></figcaption></figure>

<figure><img src=".gitbook/assets/image (19).png" alt="IAM User Policy"><figcaption><p>IAM User Policy</p></figcaption></figure>

### IAM Group

To view <mark style="color:purple;">IAM groups</mark>, enter `iam:g` in the command prompt to display a list of groups. Select a group and press `d` to display its details: ID, ARN, path, creation date, users, attached managed policies and inline policies with their statements (press `j` to switch to the raw JSON and back). Pressing Enter lists only its users, and `Shift+P` only its attached managed policies; there, Enter shows the document of a policy and `d` its details. To go back to the previous page, press the escape key. You can also download a CSV file using the `z` command.

<figure><img src=".gitbook/assets/image (20).png" alt="IAM Group"><figcaption><p>IAM Group</p></figcaption></figure>

<figure><img src=".gitbook/assets/image (11).png" alt="Group Policy"><figcaption><p>Group Policy</p></figcaption></figure>

### IAM Roles

To view <mark style="color:purple;">IAM roles</mark>, enter `iam:r` in the command prompt and press Enter to display a list of user roles. Select a role and press Enter to see what it allows: the statements of its attached managed policies (default version) and of its inline policies, with a notice when it has a permissions boundary, which can limit them. Press `d`, in the list or on that page, to see its details: ID, ARN, path, description, creation date, maximum session duration, last use, permissions boundary, trust policy and tags. On both pages `j` switches to the raw JSON and back. `Shift+P` lists only the attached managed policies; there, Enter shows the document of a policy and `d` its details. To return to the previous page, press the Escape key. To download a CSV file, use the `z` command

<figure><img src=".gitbook/assets/image (8).png" alt="IAM Role Page"><figcaption><p>IAM Role Page</p></figcaption></figure>

<figure><img src=".gitbook/assets/image (18).png" alt="IAM Role Policy Page"><figcaption><p>IAM Role Policy Page</p></figcaption></figure>

### IAM Policies

To view <mark style="color:purple;">IAM policies</mark>, enter `iam:p` in the command prompt. One list shows all customer managed policies, the AWS managed policies in use (attached to a user, group or role, or set as a permissions boundary), and the inline policies of all users, groups and roles. The `Type` column tells them apart: `Customer`, `AWS` or `Inline`. `Attached-To` shows the owner of an inline policy, for example `role/app`, and for a managed policy the number of users, groups and roles it is attached to, plus the number that use it as their permissions boundary. IAM keeps no creation date for inline policies. Select a policy and press Enter to see its document (the default version of a managed policy). Press `d`, in the list or on that page, to see its details: type, ARN, ID, path, description, default version, dates, tags and the users, groups and roles that use it; for an inline policy, its owner. On both pages `j` switches to the raw JSON and back. The list needs the `iam:GetAccountAuthorizationDetails` permission. To download a CSV file, use the `z` command.

### EBS

To view <mark style="color:green;">EBS volumes</mark>, enter `ebs` in the command prompt and press Enter to show a list of volumes. Select a volume and press Enter to view its details. To return to the previous page, press the Escape key.

<figure><img src=".gitbook/assets/image (29).png" alt="EBS Page"><figcaption><p>EBS Page</p></figcaption></figure>

<figure><img src=".gitbook/assets/image (15).png" alt="EBS Details Page"><figcaption><p>EBS Details Page</p></figcaption></figure>

### SQS

To view <mark style="color:orange;">SQS queues</mark>, enter `sqs` in the command prompt and press Enter to display a list of queues. Select a queue and press Enter to view its details. To go back to the previous page, press the Escape key.

<figure><img src=".gitbook/assets/image.png" alt="SQS Page"><figcaption><p>SQS Page</p></figcaption></figure>

<figure><img src=".gitbook/assets/image (23).png" alt="SQS Details Page"><figcaption><p>SQS Details Page</p></figcaption></figure>

### Lambda

View all your Lambda functions easily by entering 'lambda' command in your terminal prompt.

<figure><img src=".gitbook/assets/image (12).png" alt=""><figcaption></figcaption></figure>

### Amazon MQ

To view <mark style="color:orange;">Amazon MQ brokers</mark>, enter `mq` (or `amazonmq`, `broker`) in the command prompt. The list shows each broker's ID, name, engine and version (ActiveMQ or RabbitMQ), deployment mode, state, instance type, creation time and web console URL (two URLs for an active/standby broker, one per instance; the URL is empty while a broker is still being created). Sort with `Shift+I` (ID), `Shift+N` (name), `Shift+G` (engine), `Shift+M` (deployment mode), `Shift+S` (state) and `Shift+T` (created).

Press `c` to copy the selected broker's web console URL to the clipboard. cloudlens looks the URL up again when you press the key, and the status bar shows it, so you can also read it there; for an active/standby broker it also shows the other instance's URL (only the active instance serves the console). Paste the URL in a browser and sign in with a broker user (ActiveMQ: a user with console access; RabbitMQ: the admin user set when the broker was created).

Press Enter to view a broker's details: the console URL(s) first, then the engine, deployment mode, maintenance window, encryption, configuration and logs, the network settings (public accessibility, subnets, security groups), each broker instance with its IP address and endpoints, the broker users (username, console access, groups, pending change) and tags. Amazon MQ never returns user passwords: they are set when a user is created or updated and cannot be read back, so the details page says so instead of showing one. Press `j` to switch to the raw JSON and back.

Amazon MQ is a LocalStack Pro service: with the community edition (`--localstack`), the list stays empty and the status bar shows the error.

### RDS

To view <mark style="color:orange;">RDS DB instances</mark>, enter `rds` (or `db`) in the command prompt. Aurora cluster members are DB instances too, so they are listed with their cluster in the Cluster column. The list shows each instance's identifier, cluster, engine and version, class, status, Multi-AZ, endpoint (`address:port`, empty while the instance is being created), allocated storage in GB (`-` for Aurora, DocumentDB and Neptune, whose storage belongs to the cluster), VPC and creation time. Sort with `Shift+I` (identifier), `Shift+L` (cluster), `Shift+G` (engine), `Shift+A` (class), `Shift+S` (status) and `Shift+T` (created).

Press Enter to view an instance's details: identity, engine and pending changes, read replicas, connectivity (endpoint, VPC, subnet group and subnets, availability zones, security groups), storage and encryption, backup and maintenance settings, monitoring, parameter and option groups, and tags. Press `j` to switch to the raw JSON and back.

RDS is a LocalStack Pro service: with the community edition (`--localstack`), the list stays empty and the status bar shows the error.

Press `b` on an instance to view its backups (see [RDS backups](./#rds-backups)).

### RDS backups

To view <mark style="color:orange;">RDS backups</mark>, enter `rds:b` (or `rdssnap`, `dbbackups`) in the command prompt. The list shows the DB snapshots (automated, manual and those of AWS Backup) and the DB cluster snapshots (Aurora, DocumentDB, Neptune and Multi-AZ DB clusters) of the region: snapshot identifier, source (the DB instance or DB cluster), kind (`instance` or `cluster`), type (`manual`, `automated`, `awsbackup`, ...), engine and version, status (with the progress of a snapshot being made), size in GB (`-` for Aurora, DocumentDB and Neptune), encryption and creation time. Sort with `Shift+I` (identifier), `Shift+O` (source), `Shift+K` (kind), `Shift+Y` (type), `Shift+G` (engine), `Shift+S` (status) and `Shift+T` (created).

In the RDS view, press `b` on a DB instance to view only its backups: its DB snapshots, and the DB cluster snapshots of its cluster when it belongs to one (an Aurora, DocumentDB or Neptune instance has no DB snapshots of its own).

Press Enter to view a snapshot's details: identity, type and status, source instance or cluster, engine, creation and database times, copy source, storage and encryption, the source database settings, and tags. Press `j` to switch to the raw JSON and back.

### CloudFront

To view <mark style="color:orange;">CloudFront distributions</mark> (the AWS CDN), enter `cloudfront` (or `cf`, `cdn`) in the command prompt. The list shows each distribution's ID, CloudFront domain name (`xxx.cloudfront.net`), alternate domain names (CNAMEs; the first one and how many more, `www.example.com (+2)`), origins (the same way), status (`Deployed`, `InProgress`; a staging distribution is marked `(staging)`), whether it is enabled, price class (`All`, `200`, `100`), HTTP versions, AWS WAF web ACL, comment and last modified time. Sort with `Shift+I` (ID), `Shift+N` (domain name), `Shift+A` (aliases), `Shift+O` (origins), `Shift+S` (status), `Shift+M` (comment) and `Shift+T` (last modified).

Press `c` to copy the selected distribution's CloudFront domain name to the clipboard; it is also shown in the status bar.

Press Enter to view a distribution's details: identity, status and settings (price class, HTTP versions, IPv6, default root object, WAF web ACL, running invalidations), alternate domain names, viewer certificate, each origin (type, protocol and ports, origin access control or identity, Origin Shield, timeouts, custom header names; header values are left out because they are often a shared secret with the origin), origin groups, cache behaviors (path, origin, viewer protocol, allowed methods, cache policy, compression, CloudFront Functions and Lambda@Edge), custom error responses, geo restriction, standard logging and tags. Press `j` to switch to the raw JSON and back.

CloudFront is a global service: cloudlens always calls its API in `us-east-1` (`cn-northwest-1` for China regions), so the list is the same whichever region is selected, and switching regions lists the same distributions again. CloudFront is a LocalStack Pro service: with the community edition (`--localstack`), the list stays empty and the status bar shows the error.

### EKS

To view <mark style="color:orange;">EKS clusters</mark>, enter `eks` in the command prompt. The list shows each cluster's name, status, Kubernetes version, platform version (`eks.7`), API server endpoint (shortened: `A95FBC0B….gr7.us-east-1`; the details have the full URL), VPC, number of managed node groups (`?` when they could not be listed) and creation time. Sort with `Shift+N` (name), `Shift+S` (status), `Shift+V` (version), `Shift+G` (node groups) and `Shift+T` (created).

Press Enter to view a cluster's details: status, versions, support type, cluster role and ARN; the API server endpoint with its public access (and allowed CIDRs) and private access, the OIDC issuer and the authentication mode; networking (VPC, subnets, security groups, cluster security group, service CIDR); control plane logging (enabled and disabled log types); secrets encryption; EKS Auto Mode (when on); health issues; and tags. Press `j` to switch to the raw JSON and back.

Press `n` on a cluster to view its managed node groups.

EKS is a LocalStack Pro service: with the community edition (`--localstack`), the list stays empty and the status bar shows the error.

### EKS node groups

To view the <mark style="color:orange;">managed node groups</mark> (the compute of EKS clusters) of every cluster in the region, enter `eks:n` (or `nodegroups`, `ng`) in the command prompt; press `n` in the EKS view to see only those of the selected cluster. The list shows each node group's name, cluster, status, capacity type (`ON_DEMAND`, `SPOT`), instance types (the first one and how many more, `m6i.large (+1)`), AMI type, desired, minimum and maximum size, Kubernetes version, AMI release version and creation time. Sort with `Shift+N` (name), `Shift+L` (cluster), `Shift+S` (status), `Shift+Y` (capacity), `Shift+I` (instance types), `Shift+A` (AMI type), `Shift+V` (version) and `Shift+T` (created).

Press Enter to view a node group's details: status, capacity type, instance and AMI types, disk size, versions and ARN; scaling (desired, minimum, maximum, max unavailable during updates, node auto repair); the node role, launch template, Auto Scaling groups and subnets; remote (SSH) access; Kubernetes labels and taints; health issues; and tags. Press `j` to switch to the raw JSON and back.

## GCP Resources

### Storage

To view the <mark style="color:orange;">Storage buckets</mark> page, use the command `storage` in your prompt. Pressing enter will display all the available buckets, folders, and files. You can use the escape key to go back to the previous page.. Additionally, you can download a CSV file using the `z` command.

<figure><img src=".gitbook/assets/gcp_storage.png" alt="S3 Page"><figcaption><p>Storage Page</p></figcaption></figure>

<figure><img src=".gitbook/assets/gcp_storage_details.png" alt="Storage Details Page"><figcaption><p>Storage Details Page</p></figcaption></figure>

### VM

To view the <mark style="color:purple;">VM</mark> page, enter the command `vm` in your prompt. Pressing enter will display all available instances. To view specific details about an instance, select it and press enter to display its details (press `j` to switch to the raw JSON and back). You can use the escape key to navigate back to the previous page. Additionally, you can download a CSV file by using the `z` command.

<figure><img src=".gitbook/assets/gcp_vm.png" alt="VM Page"><figcaption><p>VM Page</p></figcaption></figure>

<figure><img src=".gitbook/assets/gcp_vm_details.png" alt="VM Details Page"><figcaption><p>VM Details Page</p></figcaption></figure>

### VM Snapshot

To access the <mark style="color:blue;">VM snapshots</mark> page, enter `vm:S` in your prompt and press Enter. This will display a list of all available snapshots. Select a snapshot to view its details, then press Enter again. To return to the previous page, press the Escape key.

<figure><img src=".gitbook/assets/gcp_vm_snapshots.png" alt="VM Snapshot Page"><figcaption><p>VM Snapshot Page</p></figcaption></figure>

<figure><img src=".gitbook/assets/gcp_snapshot_details.png" alt="VM Snapshot Details Page"><figcaption><p>VM Snapshot Details Page</p></figcaption></figure>

### VM Image

To access the <mark style="color:blue;">VM image</mark> page, enter `vm:I` in your prompt and press Enter. This will display a list of all available images. Select an image to view its details, then press Enter again. To return to the previous page, press the Escape key.

<figure><img src=".gitbook/assets/gcp_vm_images.png" alt="VM Image Page"><figcaption><p>VM Image Page</p></figcaption></figure>

<figure><img src=".gitbook/assets/gcp_image_details.png" alt="VM Image Details Page"><figcaption><p>VM Image Details Page</p></figcaption></figure>

### Disk

To view <mark style="color:green;">Disks</mark>, enter `disk` in the command prompt and press Enter to show a list of disks. Select a disk and press Enter to view its details. To return to the previous page, press the Escape key.

<figure><img src=".gitbook/assets/gcp_disks.png" alt="Disk Page"><figcaption><p>Disk Page</p></figcaption></figure>

<figure><img src=".gitbook/assets/gcp_disks_details.png" alt="Disk Details Page"><figcaption><p>Disk Details Page</p></figcaption></figure>
