# Design system: Non-functional requirements

This area defines the non-functional requirements of the whole design system.

## Non-functional requirements

- <a id="ui-0180"></a>**UI-0180** Supply chain: the design system has no dependencies that run an install script. ([Judgement: the npm supply-chain controls (ADR 0015)][adr-0015])
- <a id="ui-0181"></a>**UI-0181** Single source: a UI keeps no copy of a token or a component. A change to a token or a component appears in each UI at its next build. ([Judgement: one design system (ADR 0016)][adr-0016])
- <a id="ui-0182"></a>**UI-0182** Third-party notices: each UI's build contains the file `third-party-notices.txt` at the UI's root. The file contains the licence files of each npm package that has code in the bundle, including the Tailwind CSS styles and the bundler runtime, and links to the source of each package at its version. The build fails when such a package has no licence file. ([Judgement: the licence notices of each image (ADR 0018)][adr-0018])

[adr-0015]: ../../../../docs/adr/0015-web-toolchain-and-npm-supply-chain-controls.md
[adr-0016]: ../../../../docs/adr/0016-design-system-on-shadcn-base-ui-and-dtcg-tokens.md
[adr-0018]: ../../../../docs/adr/0018-container-images-with-a-web-ui-build-stage.md
