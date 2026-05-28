# k6-oci-examples

This repository contains small, focused examples that show how to build k6 extensions for OCI use cases.

Each example is standalone and keeps the code intentionally compact so the extension pattern is easy to follow.

Refer to README.md in each module for detailed documentation, installation instructions, and usage examples

## Available Examples

- [`ocisigner`](ocisigner): build a k6 extension that signs OCI requests and use it from a k6 test script
- [`unixsock`](unixsock): build a k6 output extension that streams k6 metric batches over a Unix domain socket

## Contributing

This project welcomes contributions from the community. Before submitting a pull
request, please [review our contribution guide](./CONTRIBUTING.md).

## Security

Please consult the [security guide](./SECURITY.md) for our responsible security
vulnerability disclosure process.

## License

[GNU AFFERO GENERAL PUBLIC LICENSE](./LICENSE.txt)

[THIRD_PARTY_LICENSES](./THIRD_PARTY_LICENSES.txt)

## Disclaimer:
ORACLE AND ITS AFFILIATES DO NOT PROVIDE ANY WARRANTY WHATSOEVER, EXPRESS OR IMPLIED, FOR ANY SOFTWARE, MATERIAL OR CONTENT OF ANY KIND CONTAINED OR PRODUCED WITHIN THIS REPOSITORY, AND IN PARTICULAR SPECIFICALLY DISCLAIM ANY AND ALL IMPLIED WARRANTIES OF TITLE, NON-INFRINGEMENT, MERCHANTABILITY, AND FITNESS FOR A PARTICULAR PURPOSE.  FURTHERMORE, ORACLE AND ITS AFFILIATES DO NOT REPRESENT THAT ANY CUSTOMARY SECURITY REVIEW HAS BEEN PERFORMED WITH RESPECT TO ANY SOFTWARE, MATERIAL OR CONTENT CONTAINED OR PRODUCED WITHIN THIS REPOSITORY.  IN ADDITION, AND WITHOUT LIMITING THE FOREGOING, THIRD PARTIES MAY HAVE POSTED SOFTWARE, MATERIAL OR CONTENT TO THIS REPOSITORY WITHOUT ANY REVIEW. USE AT YOUR OWN RISK. 