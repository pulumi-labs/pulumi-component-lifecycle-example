# Static Page Component

A Pulumi component for deploying static websites to AWS S3 with best-practice defaults.

This component abstracts the complexity of setting up AWS infrastructure for static website hosting. It automatically creates and configures S3 buckets, website settings, and security policies so you can focus on your content instead of infrastructure.

> [!NOTE]
> This code is an example. It is part of [Pulumi's documentation](https://pulumi.com/docs) and not meant to be a production-ready component.

## Usage

Build the component:
```bash
make build
```

Test the component:
```bash
make unit-test
make integration-test
```

Use it in your Pulumi program:
```bash
pulumi package add https://github.com/pulumi/pulumi-component-lifecycle-example@0.1.0
```

```yaml
name: static-page-integration-test
description: A minimal Pulumi YAML program
runtime: yaml
resources:
  my-static-page:
    type: static-page-component:StaticPage
    properties:
      indexContent: "test content"
outputs:
  endpoint: ${my-static-page.endpoint}
```

Publish to Private registry:

Run the "Release" workflow, either in the GitHub UI, or via the `gh` commandline tool:
```bash
gh workflow run release.yml
```

