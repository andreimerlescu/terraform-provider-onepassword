package onepassword

import (
	"context"

	"github.com/1password/onepassword-sdk-go"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func Provider() *schema.Provider {
	return &schema.Provider{
		Schema: map[string]*schema.Schema{
			"token": {
				Type:        schema.TypeString,
				Required:    true,
				Sensitive:   true,
				DefaultFunc: schema.EnvDefaultFunc("OP_SERVICE_ACCOUNT_TOKEN", nil),
			},
		},
		DataSourcesMap: map[string]*schema.Resource{
			"onepassword_secret": dataSourceSecret(),
		},
		ConfigureContextFunc: providerConfigure,
	}
}

func providerConfigure(ctx context.Context, d *schema.ResourceData) (interface{}, diag.Diagnostics) {
	token := d.Get("token").(string)
	client, err := onepassword.NewClient(ctx, onepassword.WithServiceAccountToken(token))
	if err != nil {
		return nil, diag.FromErr(err)
	}
	return client, nil
}

func dataSourceSecret() *schema.Resource {
	return &schema.Resource{
		ReadContext: dataSourceSecretRead,
		Schema: map[string]*schema.Schema{
			"reference": {
				Type:     schema.TypeString,
				Required: true,
			},
			"value": {
				Type:      schema.TypeString,
				Computed:  true,
				Sensitive: true,
			},
		},
	}
}

func dataSourceSecretRead(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	client := meta.(*onepassword.Client)
	reference := d.Get("reference").(string)
	secret, err := client.SecretsAPI.Resolve(ctx, reference)
	if err != nil {
		return diag.FromErr(err)
	}
	d.SetId(reference)
	if err := d.Set("value", secret); err != nil {
		return diag.FromErr(err)
	}
	return nil
}
