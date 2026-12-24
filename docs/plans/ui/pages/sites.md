# Sites

Route: `/sites`. Spec 7.2.

## Content, in order

```text
Injection sites                            (h1)
Next: {site name}

{body map, front view. Each site is a labelled region:}
  Abdomen, upper left    last used {date}
  Abdomen, upper right   last used {date}     Next
  Abdomen, lower left    not used yet
  Abdomen, lower right   …
  Left thigh · Right thigh · Back of left upper arm · Back of right upper arm

The same as a list, oldest first: site · last used · times used

Sites you use      [x] Abdomen, upper left  [x] …  [ ] Back of right upper arm        [ Save ]
```

Fixed sentence: "The next site is the one you used longest ago. You can always pick another."
After a save: a toast, "Sites saved" (without JavaScript the same words above the button).

## States
No injections yet (every site "not used yet"; the first in the list is Next); one site enabled; only pills
(the page says "You have no injections", offers [ Add medication ] (owner, 2026-12-23) and shows no map).
