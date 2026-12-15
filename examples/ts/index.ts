import * as tg from "@twingate/pulumi-twingate"
import * as pulumi from "@pulumi/pulumi"
import * as tls from "@pulumi/tls"

// Create a Twingate remote network
const remoteNetwork = new tg.TwingateRemoteNetwork("test-network-js", { name: "Office JS" })

// Create a Twingate service account
const serviceAccount = new tg.TwingateServiceAccount("ci_cd_account_js", { name: "CI CD Service JS" })

// Create a second Twingate service account
const serviceAccount2 = new tg.TwingateServiceAccount("ci_cd_account_js_2", { name: "CI CD Service JS 2" })

// Create a Twingate service account key
const serviceAccountKey = new tg.TwingateServiceAccountKey("ci_cd_key_js", { name: "CI CD Key JS", serviceAccountId: serviceAccount.id })

// Create a Twingate connecntor
const tggcpConnector = new tg.TwingateConnector("twingateConnectorJS", { remoteNetworkId: remoteNetwork.id });

// Create a Twingate group
const tgGroup = new tg.TwingateGroup("twingateGroup", {
    name: "demo group JS",
});

// Create a second Twingate group
const tgGroup2 = new tg.TwingateGroup("twingateGroup2", {
    name: "demo group JS 2",
});

// To see serviceAccountKeyOut, execute command `pulumi stack output --show-secrets`
export const serviceAccountKeyOut = pulumi.interpolate`${serviceAccountKey.token}`;

// Get group id by name
function getGroupId(groupName: string) {
    const groups: any = tg.getTwingateGroupsOutput({ name: groupName })?.groups ?? []
    return groups[0].id
}

// Create a Twingate Resource and configure resource permission
new tg.TwingateResource("twingate_home_page_js", {
    name: "Twingate Home Page JS test updated",
    address: "www.twingate.com",
    remoteNetworkId: remoteNetwork.id,
    accessGroups: [
        {
            groupId: tgGroup.id,
        },
        {
            groupId: tgGroup2.id,
        }
    ],
    accessServices: [
        {
            serviceAccountId: serviceAccount.id,
        },
        {
            serviceAccountId: serviceAccount2.id,
        }
    ],
    protocols: {
        allowIcmp: true,
        tcp: {
            policy: "RESTRICTED",
            ports: ["80"],
        },
        udp: {
            policy: "ALLOW_ALL",
        },
    }
})

// Example: Create a Resource with JIT (Just-In-Time) Access Policies
// Demonstrates group-specific access policies with different configurations:
// - Group 1: AUTO_LOCK with automatic approval (7 day duration)
// - Group 2: ACCESS_REQUEST with manual approval (2 hour duration)
new tg.TwingateResource("jit_resource_js", {
    name: "JIT Access Resource JS",
    address: "internal-app.example.com",
    remoteNetworkId: remoteNetwork.id,
    accessPolicies: [
        {
            mode: "AUTO_LOCK",
            duration: "7d",
            approvalMode: "MANUAL",
        }
    ],
    accessGroups: [
        {
            groupId: tgGroup.id,
            // Auto-lock: Access automatically expires after duration
            accessPolicies: [
                {
                    mode: "AUTO_LOCK",
                    approvalMode: "AUTOMATIC",
                    duration: "7d",
                }
            ],
        },
        {
            groupId: tgGroup2.id,
            // Access request: Requires manual approval before granting access
            accessPolicies: [
                {
                    mode: "ACCESS_REQUEST",
                    approvalMode: "MANUAL",
                    duration: "2h",
                }
            ],
        }
    ],
    protocols: {
        tcp: {
            policy: "RESTRICTED",
            ports: ["443", "8080"],
        },
    }
})

// Get Twingate connector and filter results
const result: Promise<tg.GetTwingateConnectorsResult> = tg.getTwingateConnectors({ nameContains: "twingate" });

result.then((value) => {
    const connectors = value.connectors;
    console.log(connectors);
});

// Create a Twingate DNS Filtering Profile
const exampleProfile = new tg.TwingateDNSFilteringProfile("exampleProfileJS", {
    name: "JS Pulumi DNS Filtering Profile",
    priority: 2,
    fallbackMethod: "AUTO",
    groups: [tgGroup.id],
    allowedDomains: {
        isAuthoritative: false,
        domains: [
            "twingate.com",
            "zoom.us"
        ]
    },
    deniedDomains: {
        isAuthoritative: true,
        domains: [
            "evil.example"
        ]
    },
    contentCategories: {
        blockAdultContent: true
    },
    securityCategories: {
        blockDnsRebinding: false,
        blockNewlyRegisteredDomains: false
    },
    privacyCategories: {
        blockDisguisedTrackers: true
    }
} as tg.TwingateDNSFilteringProfileArgs);

// ---------------------------------------------------------------------------
// Twingate Gateway, CAs, and SSH Resource
// ---------------------------------------------------------------------------
// Generate an RSA CA key + self-signed X.509 certificate at deploy time using
// the Pulumi tls provider. For prod, replace with your own PKI material.
const x509Key = new tls.PrivateKey("x509_key_js", {
    algorithm: "RSA",
    rsaBits: 4096,
});
const x509Cert = new tls.SelfSignedCert("x509_cert_js", {
    privateKeyPem: x509Key.privateKeyPem,
    isCaCertificate: true,
    validityPeriodHours: 8760, // 1 year
    allowedUses: [
        "key_encipherment",
        "digital_signature",
        "cert_signing",
        "crl_signing",
    ],
    subject: {
        commonName: "pulumi-twingate-tls-ca-js",
        organization: "Twingate Example",
    },
});

const tlsCa = new tg.TwingateX509CertificateAuthority("tls_ca_js", {
    name: "Pulumi TLS CA JS",
    certificate: x509Cert.certPem,
});

// Generate an ed25519 SSH CA key — its publicKeyOpenssh is the OpenSSH-format key.
const sshKey = new tls.PrivateKey("ssh_key_js", { algorithm: "ED25519" });
const sshCa = new tg.TwingateSSHCertificateAuthority("ssh_ca_js", {
    name: "Pulumi SSH CA JS",
    publicKey: sshKey.publicKeyOpenssh,
});

// Gateway sits in the remote network and brokers traffic for downstream resources.
const gateway = new tg.TwingateGateway("gateway_js", {
    address: "10.0.0.1:8443",
    remoteNetworkId: remoteNetwork.id,
    x509CaId: tlsCa.id,
    sshCaId: sshCa.id,
});

// SSH Resource reachable through the Gateway.
new tg.TwingateSSHResource("ssh_resource_js", {
    name: "Bastion SSH JS",
    address: "bastion.internal.example.com",
    remoteNetworkId: remoteNetwork.id,
    gatewayId: gateway.id,
    accessGroups: [
        {
            groupId: tgGroup.id,
        },
    ],
    // Service accounts can be granted access to PAM resources as of provider
    // v5.3.0, alongside groups rather than instead of them.
    accessServices: [
        {
            serviceAccountId: serviceAccount.id,
        },
    ],
    // Downstream/upstream ports (provider v5.1.0). Both default to 22 when
    // omitted; removing a block resets that side back to 22.
    downstream: { port: 2222 },
    upstream: { port: 22 },
});

// Web App Resource reachable through the Gateway (added in provider v5).
// Wildcard FQDNs like *.wiki.internal.example.com are accepted as of provider
// v5.3.1.
const webAppResource = new tg.TwingateWebAppResource("web_app_resource_js", {
    name: "Internal Wiki JS",
    address: "*.wiki.internal.example.com",
    remoteNetworkId: remoteNetwork.id,
    gatewayId: gateway.id,
    upstream: {
        port: 8443,
    },
    downstream: {
        port: 443,
    },
    accessGroups: [
        {
            groupId: tgGroup.id,
        },
    ],
    accessServices: [
        {
            serviceAccountId: serviceAccount.id,
        },
        {
            serviceAccountId: serviceAccount2.id,
        },
    ],
    // isAuthoritative (provider v5.3.0) decides what happens to access granted
    // outside Pulumi. Left at its default of true, anything granted in the
    // Admin console is revoked on the next update. Set it to false to manage
    // only the access listed here and leave the rest alone.
    isAuthoritative: true,
});

// Kubernetes Resource reachable through the Gateway, granting access to a
// service account only — no groups at all.
//
// inCluster: true means the Gateway uses its own in-cluster credentials, which
// requires the in-cluster API address. Set it to false instead and the
// bearerTokenFile and caFile properties become required.
const k8sResource = new tg.TwingateKubernetesResource("k8s_resource_js", {
    name: "Cluster API JS",
    address: "kubernetes.default.svc.cluster.local",
    remoteNetworkId: remoteNetwork.id,
    gatewayId: gateway.id,
    inCluster: true,
    accessServices: [
        {
            serviceAccountId: serviceAccount.id,
        },
    ],
    // Access granted elsewhere is left in place.
    isAuthoritative: false,
});

export const gatewayId = gateway.id;
export const k8sResourceId = k8sResource.id;
export const webAppResourceId = webAppResource.id;

// ---------------------------------------------------------------------------
// Twingate User
// ---------------------------------------------------------------------------
const exampleUser = new tg.TwingateUser("example_user_js", {
    email: "example.user.js@example.com",
    firstName: "Example",
    lastName: "User",
    role: "MEMBER",
    isActive: true,
});

// ---------------------------------------------------------------------------
// Connector tokens — bake into a deployment (EC2 user_data, Helm values, ...)
// ---------------------------------------------------------------------------
const connectorTokens = new tg.TwingateConnectorTokens("connector_tokens_js", {
    connectorId: tggcpConnector.id,
});
export const connectorAccessToken = pulumi.secret(connectorTokens.accessToken);
export const connectorRefreshToken = pulumi.secret(connectorTokens.refreshToken);

// ---------------------------------------------------------------------------
// Look up a Security Policy by name and apply it to a group access block.
// ---------------------------------------------------------------------------
const defaultPolicy = tg.getTwingateSecurityPolicyOutput({ name: "Default Policy" });

new tg.TwingateResource("policy_resource_js", {
    name: "Policy-bound Resource JS",
    address: "policy-app.example.com",
    remoteNetworkId: remoteNetwork.id,
    accessGroups: [
        {
            groupId: tgGroup.id,
            securityPolicyId: defaultPolicy.apply(p => p.id ?? ""),
        },
    ],
});

// ---------------------------------------------------------------------------
// Standalone access grant (provider v5.3.1)
// ---------------------------------------------------------------------------
// TwingateResourceAccess grants one Group access to a Resource from outside
// the Resource's own definition, so access can be managed in a separate place
// (another stack or module) from the Resource itself. The Resource must set
// isAuthoritative: false, or its next update revokes this grant, and must not
// list the same Group in its own accessGroups. The Kubernetes Resource above
// meets both.
const k8sResourceAccess = new tg.TwingateResourceAccess("k8s_resource_access_js", {
    resourceId: k8sResource.id,
    groupId: tgGroup2.id,
    securityPolicyId: defaultPolicy.apply(p => p.id ?? ""),
    accessPolicies: [
        {
            mode: "AUTO_LOCK",
            approvalMode: "AUTOMATIC",
            duration: "30d",
        },
    ],
});
export const k8sResourceAccessId = k8sResourceAccess.id;
