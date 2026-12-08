# Contributing

Wow, we really appreciate that you even looked at this section! We are trying to make the worlds best atomic building blocks for financial services that accelerate innovation in banking and we need your help!

You only have a fresh set of eyes once! The easiest way to contribute is to give feedback on the documentation that you are reading right now. This can be as simple as sending a message on our [Slack workspace](https://slack.moov.io/) with your feedback or updating the markdown in this documentation and issuing a pull request.

Stability is the hallmark of any good software. If you find an edge case that isn't handled please open a GitHub issue with the example data so that we can make our software more robust for everyone. We also welcome pull requests if you want to get your hands dirty.

Have a use case that we don't handle, or handle well? Start the discussion on our [Slack workspace](https://slack.moov.io/) or open a GitHub Issue. We want to make the project meet the needs of the community and keeps you using our code.

Please review our [Code of Conduct](https://github.com/moov-io/ach/blob/master/CODE_OF_CONDUCT.md) to ensure you agree with the values of this project.

We use GitHub to manage reviews of pull requests.

* If you have a trivial fix or improvement, go ahead and create a pull request with a description of the change.

* If you plan to do something more involved, first propose your ideas in a Github issue. This will avoid unnecessary work and surely give you and us a good deal of inspiration.

* Relevant coding style guidelines are the [Go Code Review Comments](https://go.dev/wiki/CodeReviewComments) and the _Formatting and style_ section of Peter Bourgon's [Go: Best Practices for Production Environments](https://peter.bourgon.org/go-in-production/#formatting-and-style).

* When in doubt follow the [Go Proverbs](https://go-proverbs.github.io/)

* Checkout this [Overview of Go Tooling](https://www.alexedwards.net/blog/an-overview-of-go-tooling) by Alex Edwards

## Getting the code

This project uses [Go Modules](https://go.dev/blog/using-go-modules) and Go 1.26 or higher. See the [Go install instructions](https://go.dev/doc/install) for help setting up Go. You can clone the repository into any directory.

```
$ git clone git@github.com:moov-io/1120x.git
$ cd 1120x
```

Then add your (or another user's) fork as a remote.

```
$ git remote add $user git@github.com:$user/1120x.git

$ git fetch $user
```

Now, feel free to branch and push (`git push $user $branch`) to your remote and send us Pull Requests!

## Adding a form

Today, IRS Form 990 is the only form that the Go code supports. The goal of this project is to support as many IRS 1120-family and related e-file forms as it can. Development is limited right now, so pull requests that add other forms are welcome.

First, open an issue to propose the form. Then use the IRS 990 code in `pkg/irs_990` as a model:

1. Add Go types for the form from the IRS XSD. See [Generating Go types from XSD files](README.md#generating-go-types-from-xsd-files).
2. Implement the `utils.Return` interface (`Parse`, `InspectData`, `ReturnVersion`, `ReturnYear`, and `ReturnType`).
3. Add the form's `ReturnTypeCd` to the switch in `CreateReturn` in `pkg/pdf_generator/xmls.go`.
4. Make sure that `data/mef/Stylesheets/<year>/` has the IRS stylesheet for the form. The generator looks for `IRS<form code>.xsl`, for example `IRS990.xsl` or `IRS990ScheduleA.xsl`. The stylesheet must also have the shared files that it includes.
5. Add sample XML and tests for the form.

## Pull Requests

A good quality PR will have the following characteristics:

* It will be a complete piece of work that adds value in some way.
* It will have a title that reflects the work within, and a summary that helps to understand the context of the change.
* There will be well written commit messages, with well crafted commits that tell the story of the development of this work.
* Ideally it will be small and easy to understand. Single commit PRs are usually easy to submit, review, and merge.
* The code contained within will meet the best practices set by the team wherever possible.
* The code is able to be merged.
* A PR does not end at submission though. A code change is not made until it is merged and used in production.

A good PR should be able to flow through a peer review system easily and quickly.

Our Build pipeline utilizes [Github Actions](https://github.com/moov-io/1120x/actions) to enforce many tools that you should add to your editor before issuing a pull request. Learn more about these tools on our [Go Report card](https://goreportcard.com/report/github.com/moov-io/1120x)
