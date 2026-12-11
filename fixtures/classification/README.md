# Local classification pilot

`scribe-local.csv` is a smoke sample that started with five images copied from
the local Scribe checkout. The initial labels were assigned by an AI
assistant after visually inspecting the images; they have not been reviewed by
a human and must not be treated as authoritative ground truth. The set is too
small and unbalanced to estimate production accuracy. Review the labels and add
independently labeled pages, including blanks and difficult mixed pages.

The original five images are included unchanged. Check their provenance and rights
before distributing this fixture beyond this repository.

## The New York Leader, 9(31)

The eight `new-york-leader-18630801-pNN.jpg` fixtures come from the
[August 1, 1863 issue's IIIF manifest](https://preserve.lehigh.edu/node/311287/book-manifest).
They follow the canvas order, with filenames numbered from 01 to 08. Each JPEG
was requested from the canvas's Image API service at `full/!2048,2048/0/default.jpg`.
The visible print and columns and the issue's English text support the expected
labels `printed,multi_column,eng`. This is a single-issue regression sample.

The classifier reports material, layout, and language. “Newspaper” and “Letters”
are routing decisions in Scribe and are outside this CSV's scoring.
