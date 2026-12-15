package main

import (
	"github.com/Twingate/pulumi-twingate/sdk/v5/go/twingate"
	"github.com/pulumi/pulumi-tls/sdk/v5/go/tls"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
)

func main() {
	pulumi.Run(func(ctx *pulumi.Context) error {
		// Create a Twingate remote network
		remoteNetwork, err := twingate.NewTwingateRemoteNetwork(ctx, "test_network_go", &twingate.TwingateRemoteNetworkArgs{
			Name: pulumi.StringPtr("Office Go"),
		})
		if err != nil {
			return err
		}

		// Create a Twingate service account
		serviceAccount, err := twingate.NewTwingateServiceAccount(ctx, "ci_cd_account_go", &twingate.TwingateServiceAccountArgs{
			Name: pulumi.StringPtr("CI CD Service Go"),
		})
		if err != nil {
			return err
		}

		// Create a second Twingate service account
		serviceAccount2, err := twingate.NewTwingateServiceAccount(ctx, "ci_cd_account_go_2", &twingate.TwingateServiceAccountArgs{
			Name: pulumi.StringPtr("CI CD Service Go 2"),
		})
		if err != nil {
			return err
		}

		// Create a Twingate service key
		serviceAccountKey, err := twingate.NewTwingateServiceAccountKey(ctx, "ci_cd_key_go", &twingate.TwingateServiceAccountKeyArgs{
			Name:             pulumi.StringPtr("CI CD key Go"),
			ServiceAccountId: serviceAccount.ID(),
		})
		if err != nil {
			return err
		}

		// To see service_account_key, execute command `pulumi stack output --show-secrets`
		ctx.Export("service_account_key", pulumi.ToSecret(serviceAccountKey.Token))

		// Create a Twingate connector
		connector, err := twingate.NewTwingateConnector(ctx, "test_connector_go", &twingate.TwingateConnectorArgs{
			RemoteNetworkId: remoteNetwork.ID(),
		})
		if err != nil {
			return err
		}

		ctx.Export("connector_id", connector.ID())

		// Create a Twingate group
		group, err := twingate.NewTwingateGroup(ctx, "twingate_group_go", &twingate.TwingateGroupArgs{
			Name: pulumi.StringPtr("Demo Group Go"),
		})
		if err != nil {
			return err
		}

		// Create a second Twingate group
		group2, err := twingate.NewTwingateGroup(ctx, "twingate_group_go_2", &twingate.TwingateGroupArgs{
			Name: pulumi.StringPtr("Demo Group Go 2"),
		})
		if err != nil {
			return err
		}

		// Create a Twingate Resource and configure resource permission
		resource, err := twingate.NewTwingateResource(ctx, "twingate_home_page_go", &twingate.TwingateResourceArgs{
			Name:            pulumi.StringPtr("Twingate Home Page Go Test"),
			Address:         pulumi.String("www.twingate.com"),
			RemoteNetworkId: remoteNetwork.ID(),
			AccessGroups: &twingate.TwingateResourceAccessGroupArray{
				&twingate.TwingateResourceAccessGroupArgs{
					GroupId: group.ID(),
				},
				&twingate.TwingateResourceAccessGroupArgs{
					GroupId: group2.ID(),
				},
			},
			AccessServices: &twingate.TwingateResourceAccessServiceArray{
				&twingate.TwingateResourceAccessServiceArgs{
					ServiceAccountId: serviceAccount.ID(),
				},
				&twingate.TwingateResourceAccessServiceArgs{
					ServiceAccountId: serviceAccount2.ID(),
				},
			},
			Protocols: &twingate.TwingateResourceProtocolsArgs{
				AllowIcmp: pulumi.BoolPtr(true),
				Tcp: &twingate.TwingateResourceProtocolsTcpArgs{
					Policy: pulumi.StringPtr("RESTRICTED"),
					Ports: pulumi.StringArray{
						pulumi.String("80"),
					},
				},
				Udp: &twingate.TwingateResourceProtocolsUdpArgs{
					Policy: pulumi.StringPtr("ALLOW_ALL"),
				},
			},
		})
		if err != nil {
			return err
		}

		ctx.Export("resource_id", resource.ID())

		// Example: Create a Resource with JIT (Just-In-Time) Access Policies
		// Demonstrates group-specific access policies with different configurations:
		// - Group 1: AUTO_LOCK with automatic approval (7 day duration)
		// - Group 2: ACCESS_REQUEST with manual approval (2 hour duration)
		_, err = twingate.NewTwingateResource(ctx, "jit_resource_go", &twingate.TwingateResourceArgs{
			Name:            pulumi.StringPtr("JIT Access Resource Go"),
			Address:         pulumi.String("internal-app.example.com"),
			RemoteNetworkId: remoteNetwork.ID(),
			AccessPolicies: &twingate.TwingateResourceAccessPolicyArray{
				&twingate.TwingateResourceAccessPolicyArgs{
					Mode:         pulumi.String("AUTO_LOCK"),
					Duration:     pulumi.String("7d"),
					ApprovalMode: pulumi.String("MANUAL"),
				},
			},
			AccessGroups: &twingate.TwingateResourceAccessGroupArray{
				&twingate.TwingateResourceAccessGroupArgs{
					GroupId: group.ID(),
					// Auto-lock: Access automatically expires after duration
					AccessPolicies: &twingate.TwingateResourceAccessGroupAccessPolicyArray{
						&twingate.TwingateResourceAccessGroupAccessPolicyArgs{
							Mode:         pulumi.String("AUTO_LOCK"),
							ApprovalMode: pulumi.String("AUTOMATIC"),
							Duration:     pulumi.String("7d"),
						},
					},
				},
				&twingate.TwingateResourceAccessGroupArgs{
					GroupId: group2.ID(),
					// Access request: Requires manual approval before granting access
					AccessPolicies: &twingate.TwingateResourceAccessGroupAccessPolicyArray{
						&twingate.TwingateResourceAccessGroupAccessPolicyArgs{
							Mode:         pulumi.String("ACCESS_REQUEST"),
							ApprovalMode: pulumi.String("MANUAL"),
							Duration:     pulumi.String("2h"),
						},
					},
				},
			},
			Protocols: &twingate.TwingateResourceProtocolsArgs{
				Tcp: &twingate.TwingateResourceProtocolsTcpArgs{
					Policy: pulumi.StringPtr("RESTRICTED"),
					Ports: pulumi.StringArray{
						pulumi.String("443"),
						pulumi.String("8080"),
					},
				},
			},
		})
		if err != nil {
			return err
		}

		// Create a Twingate DNS Filtering Profile
		_, err = twingate.NewTwingateDNSFilteringProfile(ctx, "exampleProfileGo", &twingate.TwingateDNSFilteringProfileArgs{
			Name:           pulumi.String("Go Pulumi DNS Filtering Profile"),
			Priority:       pulumi.Float64(2),
			FallbackMethod: pulumi.String("AUTO"),
			Groups:         pulumi.StringArray{group.ID()},

			AllowedDomains: &twingate.TwingateDNSFilteringProfileAllowedDomainsArgs{
				IsAuthoritative: pulumi.Bool(false),
				Domains: pulumi.StringArray{
					pulumi.String("twingate.com"),
					pulumi.String("zoom.us"),
				},
			},

			DeniedDomains: &twingate.TwingateDNSFilteringProfileDeniedDomainsArgs{
				IsAuthoritative: pulumi.Bool(true),
				Domains: pulumi.StringArray{
					pulumi.String("evil.example"),
				},
			},

			ContentCategories: &twingate.TwingateDNSFilteringProfileContentCategoriesArgs{
				BlockAdultContent: pulumi.Bool(true),
			},

			SecurityCategories: &twingate.TwingateDNSFilteringProfileSecurityCategoriesArgs{
				BlockDnsRebinding:           pulumi.Bool(false),
				BlockNewlyRegisteredDomains: pulumi.Bool(false),
			},

			PrivacyCategories: &twingate.TwingateDNSFilteringProfilePrivacyCategoriesArgs{
				BlockDisguisedTrackers: pulumi.Bool(true),
			},
		})
		if err != nil {
			return err
		}

		// ---------------------------------------------------------------------
		// Twingate Gateway, CAs, and SSH Resource
		// ---------------------------------------------------------------------
		// Generate an RSA CA key + self-signed X.509 certificate at deploy time using
		// the Pulumi tls provider. For prod, replace with your own PKI material.
		x509Key, err := tls.NewPrivateKey(ctx, "x509_key_go", &tls.PrivateKeyArgs{
			Algorithm: pulumi.String("RSA"),
			RsaBits:   pulumi.IntPtr(4096),
		})
		if err != nil {
			return err
		}
		x509Cert, err := tls.NewSelfSignedCert(ctx, "x509_cert_go", &tls.SelfSignedCertArgs{
			PrivateKeyPem:       x509Key.PrivateKeyPem,
			IsCaCertificate:     pulumi.BoolPtr(true),
			ValidityPeriodHours: pulumi.Int(8760), // 1 year
			AllowedUses: pulumi.StringArray{
				pulumi.String("key_encipherment"),
				pulumi.String("digital_signature"),
				pulumi.String("cert_signing"),
				pulumi.String("crl_signing"),
			},
			Subject: &tls.SelfSignedCertSubjectArgs{
				CommonName:   pulumi.StringPtr("pulumi-twingate-tls-ca-go"),
				Organization: pulumi.StringPtr("Twingate Example"),
			},
		})
		if err != nil {
			return err
		}

		tlsCa, err := twingate.NewTwingateX509CertificateAuthority(ctx, "tls_ca_go", &twingate.TwingateX509CertificateAuthorityArgs{
			Name:        pulumi.StringPtr("Pulumi TLS CA Go"),
			Certificate: x509Cert.CertPem,
		})
		if err != nil {
			return err
		}

		// Generate an ed25519 SSH CA key — its PublicKeyOpenssh is the OpenSSH-format key.
		sshKey, err := tls.NewPrivateKey(ctx, "ssh_key_go", &tls.PrivateKeyArgs{
			Algorithm: pulumi.String("ED25519"),
		})
		if err != nil {
			return err
		}
		sshCa, err := twingate.NewTwingateSSHCertificateAuthority(ctx, "ssh_ca_go", &twingate.TwingateSSHCertificateAuthorityArgs{
			Name:      pulumi.StringPtr("Pulumi SSH CA Go"),
			PublicKey: sshKey.PublicKeyOpenssh,
		})
		if err != nil {
			return err
		}

		// Gateway sits in the remote network and brokers traffic for downstream resources.
		gateway, err := twingate.NewTwingateGateway(ctx, "gateway_go", &twingate.TwingateGatewayArgs{
			Address:         pulumi.String("10.0.0.1:8443"),
			RemoteNetworkId: remoteNetwork.ID(),
			X509CaId:        tlsCa.ID(),
			SshCaId:         sshCa.ID(),
		})
		if err != nil {
			return err
		}

		// SSH Resource reachable through the Gateway.
		_, err = twingate.NewTwingateSSHResource(ctx, "ssh_resource_go", &twingate.TwingateSSHResourceArgs{
			Name:            pulumi.StringPtr("Bastion SSH Go"),
			Address:         pulumi.String("bastion.internal.example.com"),
			RemoteNetworkId: gateway.RemoteNetworkId,
			GatewayId:       gateway.ID(),
			AccessGroups: &twingate.TwingateSSHResourceAccessGroupArray{
				&twingate.TwingateSSHResourceAccessGroupArgs{
					GroupId: group.ID(),
				},
			},
			// Service accounts can be granted access to PAM resources as of
			// provider v5.3.0, alongside groups rather than instead of them.
			AccessServices: &twingate.TwingateSSHResourceAccessServiceArray{
				&twingate.TwingateSSHResourceAccessServiceArgs{
					ServiceAccountId: serviceAccount.ID(),
				},
			},
			// Downstream/upstream ports (provider v5.1.0). Both default to 22 when
			// omitted; removing a block resets that side back to 22.
			Downstream: &twingate.TwingateSSHResourceDownstreamArgs{
				Port: pulumi.Int(2222),
			},
			Upstream: &twingate.TwingateSSHResourceUpstreamArgs{
				Port: pulumi.Int(22),
			},
		})
		if err != nil {
			return err
		}

		// Web App Resource reachable through the Gateway (added in provider v5).
		// Wildcard FQDNs like *.wiki.internal.example.com are accepted as of
		// provider v5.3.1.
		webAppResource, err := twingate.NewTwingateWebAppResource(ctx, "web_app_resource_go", &twingate.TwingateWebAppResourceArgs{
			Name:            pulumi.StringPtr("Internal Wiki Go"),
			Address:         pulumi.String("*.wiki.internal.example.com"),
			RemoteNetworkId: gateway.RemoteNetworkId,
			GatewayId:       gateway.ID(),
			Upstream: &twingate.TwingateWebAppResourceUpstreamArgs{
				Port: pulumi.Int(8443),
			},
			Downstream: &twingate.TwingateWebAppResourceDownstreamArgs{
				Port: pulumi.Int(443),
			},
			AccessGroups: &twingate.TwingateWebAppResourceAccessGroupArray{
				&twingate.TwingateWebAppResourceAccessGroupArgs{
					GroupId: group.ID(),
				},
			},
			AccessServices: &twingate.TwingateWebAppResourceAccessServiceArray{
				&twingate.TwingateWebAppResourceAccessServiceArgs{
					ServiceAccountId: serviceAccount.ID(),
				},
				&twingate.TwingateWebAppResourceAccessServiceArgs{
					ServiceAccountId: serviceAccount2.ID(),
				},
			},
			// IsAuthoritative (provider v5.3.0) decides what happens to access
			// granted outside Pulumi. Left at its default of true, anything
			// granted in the Admin console is revoked on the next update. Set it
			// to false to manage only the access listed here and leave the rest
			// alone.
			IsAuthoritative: pulumi.BoolPtr(true),
		})
		if err != nil {
			return err
		}

		// Kubernetes Resource reachable through the Gateway, granting access to
		// a service account only - no groups at all.
		//
		// InCluster true means the Gateway uses its own in-cluster credentials,
		// which requires the in-cluster API address. Set it to false instead and
		// the BearerTokenFile and CaFile arguments become required.
		k8sResource, err := twingate.NewTwingateKubernetesResource(ctx, "k8s_resource_go", &twingate.TwingateKubernetesResourceArgs{
			Name:            pulumi.StringPtr("Cluster API Go"),
			Address:         pulumi.String("kubernetes.default.svc.cluster.local"),
			RemoteNetworkId: gateway.RemoteNetworkId,
			GatewayId:       gateway.ID(),
			InCluster:       pulumi.BoolPtr(true),
			AccessServices: &twingate.TwingateKubernetesResourceAccessServiceArray{
				&twingate.TwingateKubernetesResourceAccessServiceArgs{
					ServiceAccountId: serviceAccount.ID(),
				},
			},
			// Access granted elsewhere is left in place.
			IsAuthoritative: pulumi.BoolPtr(false),
		})
		if err != nil {
			return err
		}

		ctx.Export("gateway_id", gateway.ID())
		ctx.Export("web_app_resource_id", webAppResource.ID())
		ctx.Export("k8s_resource_id", k8sResource.ID())

		// ---------------------------------------------------------------------
		// Twingate User
		// ---------------------------------------------------------------------
		_, err = twingate.NewTwingateUser(ctx, "example_user_go", &twingate.TwingateUserArgs{
			Email:     pulumi.String("example.user.go@example.com"),
			FirstName: pulumi.StringPtr("Example"),
			LastName:  pulumi.StringPtr("User"),
			Role:      pulumi.StringPtr("MEMBER"),
			IsActive:  pulumi.BoolPtr(true),
		})
		if err != nil {
			return err
		}

		// ---------------------------------------------------------------------
		// Connector tokens — bake into a deployment (EC2 user_data, Helm, ...)
		// ---------------------------------------------------------------------
		connectorTokens, err := twingate.NewTwingateConnectorTokens(ctx, "connector_tokens_go", &twingate.TwingateConnectorTokensArgs{
			ConnectorId: connector.ID(),
		})
		if err != nil {
			return err
		}
		ctx.Export("connector_access_token", pulumi.ToSecret(connectorTokens.AccessToken))
		ctx.Export("connector_refresh_token", pulumi.ToSecret(connectorTokens.RefreshToken))

		// ---------------------------------------------------------------------
		// Look up a Security Policy by name and apply it to a group access block.
		// ---------------------------------------------------------------------
		defaultPolicy := twingate.GetTwingateSecurityPolicyOutput(ctx, twingate.GetTwingateSecurityPolicyOutputArgs{
			Name: pulumi.String("Default Policy"),
		})
		_, err = twingate.NewTwingateResource(ctx, "policy_resource_go", &twingate.TwingateResourceArgs{
			Name:            pulumi.StringPtr("Policy-bound Resource Go"),
			Address:         pulumi.String("policy-app.example.com"),
			RemoteNetworkId: remoteNetwork.ID(),
			AccessGroups: &twingate.TwingateResourceAccessGroupArray{
				&twingate.TwingateResourceAccessGroupArgs{
					GroupId:          group.ID(),
					SecurityPolicyId: defaultPolicy.Id(),
				},
			},
		})
		if err != nil {
			return err
		}

		// ---------------------------------------------------------------------
		// Standalone access grant (provider v5.3.1)
		// ---------------------------------------------------------------------
		// TwingateResourceAccess grants one Group access to a Resource from
		// outside the Resource's own definition, so access can be managed in a
		// separate place (another stack or module) from the Resource itself.
		// The Resource must set IsAuthoritative to false, or its next update
		// revokes this grant, and must not list the same Group in its own
		// AccessGroups. The Kubernetes Resource above meets both.
		k8sResourceAccess, err := twingate.NewTwingateResourceAccess(ctx, "k8s_resource_access_go", &twingate.TwingateResourceAccessArgs{
			ResourceId:       k8sResource.ID(),
			GroupId:          group2.ID(),
			SecurityPolicyId: defaultPolicy.Id(),
			AccessPolicies: twingate.TwingateResourceAccessAccessPolicyArray{
				&twingate.TwingateResourceAccessAccessPolicyArgs{
					Mode:         pulumi.String("AUTO_LOCK"),
					ApprovalMode: pulumi.String("AUTOMATIC"),
					Duration:     pulumi.String("30d"),
				},
			},
		})
		if err != nil {
			return err
		}
		ctx.Export("k8s_resource_access_id", k8sResourceAccess.ID())

		// ---------------------------------------------------------------------
		// Data-source examples (mirroring TS/Python/.NET)
		// ---------------------------------------------------------------------
		connectorsResult, err := twingate.GetTwingateConnectors(ctx, &twingate.GetTwingateConnectorsArgs{
			NameContains: pulumi.StringRef("t"),
		}, nil)
		if err != nil {
			return err
		}
		for _, c := range connectorsResult.Connectors {
			ctx.Log.Info("Connector "+c.Name+" -> "+c.RemoteNetworkId, nil)
		}

		groupsResult, err := twingate.GetTwingateGroups(ctx, &twingate.GetTwingateGroupsArgs{
			NameContains: pulumi.StringRef("demo"),
		}, nil)
		if err != nil {
			return err
		}
		for _, g := range groupsResult.Groups {
			ctx.Log.Info("Group "+g.Name+" (id="+g.Id+")", nil)
		}

		return nil
	})
}
