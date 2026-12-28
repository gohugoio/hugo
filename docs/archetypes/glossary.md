---
title: {{ replace .File.ContentBaseName "-" " " }}
params:
  reference:
  variants: []
---

<!--
Glossary terms are maintained on dedicated individual pages within the documentation. These pages act as a central repository for all term definitions, although they are not directly visible to site visitors.

Definitions must be presented in complete sentences, with the first sentence always explicitly introducing the term being defined. The first occurrence of the term itself, along with any other referenced glossary terms, should be presented in italics within the definition. However, when a term is an alias for another term, the definition can simply refer to the other term, such as "See [_page kind_](g)." These guidelines aim to enhance the readability and consistency of all glossary definitions.

The "reference" field in the front matter of each definition page should be used to include a "See details" link at the end of the definition. This allows for flexible placement of the definition within the documentation while maintaining a central source for the definition itself. The value in the "reference" field must be either the logical path of the relevant page within the documentation structure, optionally followed by a fragment, or an absolute URL to an external page.

The "variants" field in the front matter of each definition page should be used to list other forms of the term that may be used as link text when linking to the term, such as "chaining" for "chain" or "localized" for "localization". Enter each variant in lowercase, as an array such as [chaining]. Do not list the singular or plural form of the term, because glossary links resolve those forms automatically. Leave the field empty if the term has no other forms.
-->
