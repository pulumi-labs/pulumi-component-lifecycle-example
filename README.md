# Static Page Component

A Pulumi component for deploying static websites to AWS S3 with best-practice defaults.

This component abstracts the complexity of setting up AWS infrastructure for static website hosting. It automatically creates and configures S3 buckets, website settings, and security policies so you can focus on your content instead of infrastructure.

> [!NOTE]
> This code is an example. It is part of [Pulumi's documentation](https://pulumi.com/docs) and not meant to be a production-ready component.

## Usage

Build the component:
```bash
go build -o bin/pulumi-resource-static-page-component .
```

Use it in your Pulumi program:
```yaml
resources:
  myWebsite:
    type: static-page-component:StaticPage
    properties:
      # Component properties here
```

