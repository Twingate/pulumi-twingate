using System;
using System.Collections.Generic;
using Pulumi;
using Pulumi.Tls;
using Pulumi.Tls.Inputs;
using Twingate.Twingate;
using Twingate.Twingate.Inputs;
using Twingate.Twingate.Outputs;

await Deployment.RunAsync(() =>
{
    // Create a Twingate remote network
    var remoteNetwork = new TwingateRemoteNetwork("test_network_cs", new TwingateRemoteNetworkArgs
    {
        Name = "Office CS",
    });

    // Create a Twingate service account
    var serviceAccount = new TwingateServiceAccount("ci_cd_account_cs", new TwingateServiceAccountArgs
    {
        Name = "CI CD Service CS",
    });

    // Create a second Twingate service account
    var serviceAccount2 = new TwingateServiceAccount("ci_cd_account_cs_2", new TwingateServiceAccountArgs
    {
        Name = "CI CD Service CS 2",
    });

    // Create a Twingate service key
    var serviceAccountKey = new TwingateServiceAccountKey("ci_cd_key_cs", new TwingateServiceAccountKeyArgs
    {
        Name = "CI CD Key CS",
        ServiceAccountId = serviceAccount.Id,
    });

    // Create a Twingate connector
    var tggcpConnector = new TwingateConnector("twingateConnectorCS", new TwingateConnectorArgs
    {
        RemoteNetworkId = remoteNetwork.Id,
    });

    // Create a Twingate group
    var tgGroup = new TwingateGroup("twingateGroup", new TwingateGroupArgs
    {
        Name = "demo group CS",
    });

    // Create a second Twingate group
    var tgGroup2 = new TwingateGroup("twingateGroup2", new TwingateGroupArgs
    {
        Name = "demo group CS 2",
    });

    // Create a Twingate Resource and configure resource permission
    var twingateResource = new TwingateResource("twingate_home_page_cs", new TwingateResourceArgs
    {
        Name = "Twingate Home Page CS test updated",
        Address = "www.twingate.com",
        RemoteNetworkId = remoteNetwork.Id,
        AccessGroups = new[]
        {
            new TwingateResourceAccessGroupArgs
            {
                GroupId = tgGroup.Id,
            },
            new TwingateResourceAccessGroupArgs
            {
                GroupId = tgGroup2.Id,
            },
        },
        AccessServices = new[]
        {
            new TwingateResourceAccessServiceArgs
            {
                ServiceAccountId = serviceAccount.Id,
            },
            new TwingateResourceAccessServiceArgs
            {
                ServiceAccountId = serviceAccount2.Id,
            },
        },
        Protocols = new TwingateResourceProtocolsArgs
        {
            AllowIcmp = true,
            Tcp = new TwingateResourceProtocolsTcpArgs
            {
                Policy = "RESTRICTED",
                Ports = { "80" },
            },
            Udp = new TwingateResourceProtocolsUdpArgs
            {
                Policy = "ALLOW_ALL",
            },
        },
    });

    // Example: Create a Resource with JIT (Just-In-Time) Access Policies
    // Demonstrates group-specific access policies with different configurations:
    // - Group 1: AUTO_LOCK with automatic approval (7 day duration)
    // - Group 2: ACCESS_REQUEST with manual approval (2 hour duration)
    var jitResource = new TwingateResource("jit_resource_cs", new TwingateResourceArgs
    {
        Name = "JIT Access Resource CS",
        Address = "internal-app.example.com",
        RemoteNetworkId = remoteNetwork.Id,
        AccessPolicies = new[]
        {
            new TwingateResourceAccessPolicyArgs
            {
                Mode = "AUTO_LOCK",
                Duration = "7d",
                ApprovalMode = "MANUAL",
            },
        },
        AccessGroups = new[]
        {
            new TwingateResourceAccessGroupArgs
            {
                GroupId = tgGroup.Id,
                // Auto-lock: Access automatically expires after duration
                AccessPolicies = new[]
                {
                    new TwingateResourceAccessGroupAccessPolicyArgs
                    {
                        Mode = "AUTO_LOCK",
                        ApprovalMode = "AUTOMATIC",
                        Duration = "7d",
                    },
                },
            },
            new TwingateResourceAccessGroupArgs
            {
                GroupId = tgGroup2.Id,
                // Access request: Requires manual approval before granting access
                AccessPolicies = new[]
                {
                    new TwingateResourceAccessGroupAccessPolicyArgs
                    {
                        Mode = "ACCESS_REQUEST",
                        ApprovalMode = "MANUAL",
                        Duration = "2h",
                    },
                },
            },
        },
        Protocols = new TwingateResourceProtocolsArgs
        {
            Tcp = new TwingateResourceProtocolsTcpArgs
            {
                Policy = "RESTRICTED",
                Ports = { "443", "8080" },
            },
        },
    });

    // Specify the additional criteria to filter the Twingate groups
    var groupsArgs = new GetTwingateGroupsArgs
    {
        NameContains = "Everyone",
        IsActive = true,
    };

    // Invoke the GetTwingateGroups function asynchronously with the specified criteria
    var groupsResultTask = GetTwingateGroups.InvokeAsync(groupsArgs);

    // Wait for the task to complete and get the result synchronously
    var groupsResult = groupsResultTask.Result;

    // Access the properties of the groups result
    foreach (var group in groupsResult.Groups)
    {
        Console.WriteLine($"Group ID: {group.Id}");
        Console.WriteLine($"Group Name: {group.Name}");
        Console.WriteLine($"Group Active: {group.IsActive}");
        Console.WriteLine($"Group Type: {group.Type}");
        Console.WriteLine();
    }

    // Specify the additional criteria to filter the Twingate connectors
    var connectorArgs = new GetTwingateConnectorsArgs
    {
        NameContains = "t",
    };

    // Invoke the GetTwingateGroups function asynchronously with the specified criteria
    var connectorsResultTask = GetTwingateConnectors.InvokeAsync(connectorArgs);

    // Wait for the task to complete and get the result synchronously
    var connectorResult = connectorsResultTask.Result;

    // Access the properties of the connector result
    foreach (var connector in connectorResult.Connectors)
    {
        Console.WriteLine($"Connector Name: {connector.Name}");
        Console.WriteLine($"Connector Remote Network ID: {connector.RemoteNetworkId}");
        Console.WriteLine($"Connector Status Updates: {connector.StatusUpdatesEnabled}");
        Console.WriteLine();
    }

    // Create a Twingate DNS Filtering Profile
    var exampleProfile = new TwingateDNSFilteringProfile("exampleProfile", new TwingateDNSFilteringProfileArgs
    {
        Name = "CS Pulumi DNS Filtering Profile",
        Priority = 2,
        FallbackMethod = "AUTO",
        Groups =
            {
                tgGroup.Id
            },
        AllowedDomains = new TwingateDNSFilteringProfileAllowedDomainsArgs
        {
            IsAuthoritative = false,
            Domains =
                {
                    "twingate.com",
                    "zoom.us"
                }
        },
        DeniedDomains = new TwingateDNSFilteringProfileDeniedDomainsArgs
        {
            IsAuthoritative = true,
            Domains =
                {
                    "evil.example"
                }
        },
        ContentCategories = new TwingateDNSFilteringProfileContentCategoriesArgs
        {
            BlockAdultContent = true
        },
        SecurityCategories = new TwingateDNSFilteringProfileSecurityCategoriesArgs
        {
            BlockDnsRebinding = false,
            BlockNewlyRegisteredDomains = false
        },
        PrivacyCategories = new TwingateDNSFilteringProfilePrivacyCategoriesArgs
        {
            BlockDisguisedTrackers = true
        }
    });

    // -----------------------------------------------------------------------
    // Twingate Gateway, CAs, and SSH Resource
    // -----------------------------------------------------------------------
    // Generate an RSA CA key + self-signed X.509 certificate at deploy time using
    // the Pulumi tls provider. For prod, replace with your own PKI material.
    var x509Key = new PrivateKey("x509_key_cs", new PrivateKeyArgs
    {
        Algorithm = "RSA",
        RsaBits = 4096,
    });
    var x509Cert = new SelfSignedCert("x509_cert_cs", new SelfSignedCertArgs
    {
        PrivateKeyPem = x509Key.PrivateKeyPem,
        IsCaCertificate = true,
        ValidityPeriodHours = 8760, // 1 year
        AllowedUses =
        {
            "key_encipherment",
            "digital_signature",
            "cert_signing",
            "crl_signing",
        },
        Subject = new SelfSignedCertSubjectArgs
        {
            CommonName = "pulumi-twingate-tls-ca-cs",
            Organization = "Twingate Example",
        },
    });

    var tlsCa = new TwingateX509CertificateAuthority("tls_ca_cs", new TwingateX509CertificateAuthorityArgs
    {
        Name = "Pulumi TLS CA CS",
        Certificate = x509Cert.CertPem,
    });

    // Generate an ed25519 SSH CA key — its PublicKeyOpenssh is the OpenSSH-format key.
    var sshKey = new PrivateKey("ssh_key_cs", new PrivateKeyArgs
    {
        Algorithm = "ED25519",
    });
    var sshCa = new TwingateSSHCertificateAuthority("ssh_ca_cs", new TwingateSSHCertificateAuthorityArgs
    {
        Name = "Pulumi SSH CA CS",
        PublicKey = sshKey.PublicKeyOpenssh,
    });

    // Gateway sits in the remote network and brokers traffic for downstream resources.
    var gateway = new TwingateGateway("gateway_cs", new TwingateGatewayArgs
    {
        Address = "10.0.0.1:8443",
        RemoteNetworkId = remoteNetwork.Id,
        X509CaId = tlsCa.Id,
        SshCaId = sshCa.Id,
    });

    // SSH Resource reachable through the Gateway.
    new TwingateSSHResource("ssh_resource_cs", new TwingateSSHResourceArgs
    {
        Name = "Bastion SSH CS",
        Address = "bastion.internal.example.com",
        RemoteNetworkId = remoteNetwork.Id,
        GatewayId = gateway.Id,
        AccessGroups = new[]
        {
            new TwingateSSHResourceAccessGroupArgs
            {
                GroupId = tgGroup.Id,
            },
        },
        // Service accounts can be granted access to PAM resources as of
        // provider v5.3.0, alongside groups rather than instead of them.
        AccessServices = new[]
        {
            new TwingateSSHResourceAccessServiceArgs
            {
                ServiceAccountId = serviceAccount.Id,
            },
        },
        // Downstream/upstream ports (provider v5.1.0). Both default to 22 when
        // omitted; removing a block resets that side back to 22.
        Downstream = new TwingateSSHResourceDownstreamArgs
        {
            Port = 2222,
        },
        Upstream = new TwingateSSHResourceUpstreamArgs
        {
            Port = 22,
        },
    });

    // Web App Resource reachable through the Gateway (added in provider v5).
    // Wildcard FQDNs like *.wiki.internal.example.com are accepted as of
    // provider v5.3.1.
    var webAppResource = new TwingateWebAppResource("web_app_resource_cs", new TwingateWebAppResourceArgs
    {
        Name = "Internal Wiki CS",
        Address = "*.wiki.internal.example.com",
        RemoteNetworkId = remoteNetwork.Id,
        GatewayId = gateway.Id,
        Upstream = new TwingateWebAppResourceUpstreamArgs
        {
            Port = 8443,
        },
        Downstream = new TwingateWebAppResourceDownstreamArgs
        {
            Port = 443,
        },
        AccessGroups = new[]
        {
            new TwingateWebAppResourceAccessGroupArgs
            {
                GroupId = tgGroup.Id,
            },
        },
        AccessServices = new[]
        {
            new TwingateWebAppResourceAccessServiceArgs
            {
                ServiceAccountId = serviceAccount.Id,
            },
            new TwingateWebAppResourceAccessServiceArgs
            {
                ServiceAccountId = serviceAccount2.Id,
            },
        },
        // IsAuthoritative (provider v5.3.0) decides what happens to access
        // granted outside Pulumi. Left at its default of true, anything granted
        // in the Admin console is revoked on the next update. Set it to false to
        // manage only the access listed here and leave the rest alone.
        IsAuthoritative = true,
    });

    // Kubernetes Resource reachable through the Gateway, granting access to a
    // service account only - no groups at all.
    //
    // InCluster true means the Gateway uses its own in-cluster credentials,
    // which requires the in-cluster API address. Set it to false instead and the
    // BearerTokenFile and CaFile arguments become required.
    var k8sResource = new TwingateKubernetesResource("k8s_resource_cs", new TwingateKubernetesResourceArgs
    {
        Name = "Cluster API CS",
        Address = "kubernetes.default.svc.cluster.local",
        RemoteNetworkId = remoteNetwork.Id,
        GatewayId = gateway.Id,
        InCluster = true,
        AccessServices = new[]
        {
            new TwingateKubernetesResourceAccessServiceArgs
            {
                ServiceAccountId = serviceAccount.Id,
            },
        },
        // Access granted elsewhere is left in place.
        IsAuthoritative = false,
    });

    // -----------------------------------------------------------------------
    // Twingate User
    // -----------------------------------------------------------------------
    var exampleUser = new TwingateUser("example_user_cs", new TwingateUserArgs
    {
        Email = "example.user.cs@example.com",
        FirstName = "Example",
        LastName = "User",
        Role = "MEMBER",
        IsActive = true,
    });

    // -----------------------------------------------------------------------
    // Connector tokens — bake into a deployment (EC2 user_data, Helm, ...)
    // -----------------------------------------------------------------------
    var connectorTokens = new TwingateConnectorTokens("connector_tokens_cs", new TwingateConnectorTokensArgs
    {
        ConnectorId = tggcpConnector.Id,
    });

    // -----------------------------------------------------------------------
    // Look up a Security Policy by name and apply it to a group access block.
    // -----------------------------------------------------------------------
    var defaultPolicy = GetTwingateSecurityPolicy.Invoke(new GetTwingateSecurityPolicyInvokeArgs
    {
        Name = "Default Policy",
    });

    var policyResource = new TwingateResource("policy_resource_cs", new TwingateResourceArgs
    {
        Name = "Policy-bound Resource CS",
        Address = "policy-app.example.com",
        RemoteNetworkId = remoteNetwork.Id,
        AccessGroups = new[]
        {
            new TwingateResourceAccessGroupArgs
            {
                GroupId = tgGroup.Id,
                SecurityPolicyId = defaultPolicy.Apply(p => p.Id),
            },
        },
    });

    // -----------------------------------------------------------------------
    // Standalone access grant (provider v5.3.1)
    // -----------------------------------------------------------------------
    // TwingateResourceAccess grants one Group access to a Resource from
    // outside the Resource's own definition, so access can be managed in a
    // separate place (another stack or module) from the Resource itself. The
    // Resource must set IsAuthoritative = false, or its next update revokes
    // this grant, and must not list the same Group in its own AccessGroups.
    // The Kubernetes Resource above meets both.
    var k8sResourceAccess = new TwingateResourceAccess("k8s_resource_access_cs", new TwingateResourceAccessArgs
    {
        ResourceId = k8sResource.Id,
        GroupId = tgGroup2.Id,
        SecurityPolicyId = defaultPolicy.Apply(p => p.Id),
        AccessPolicies = new[]
        {
            new TwingateResourceAccessAccessPolicyArgs
            {
                Mode = "AUTO_LOCK",
                ApprovalMode = "AUTOMATIC",
                Duration = "30d",
            },
        },
    });

    return new Dictionary<string, object?>
    {
        ["gateway_id"] = gateway.Id,
        ["web_app_resource_id"] = webAppResource.Id,
        ["k8s_resource_id"] = k8sResource.Id,
        ["k8s_resource_access_id"] = k8sResourceAccess.Id,
        ["connector_access_token"] = Output.CreateSecret(connectorTokens.AccessToken),
        ["connector_refresh_token"] = Output.CreateSecret(connectorTokens.RefreshToken),
    };
});
