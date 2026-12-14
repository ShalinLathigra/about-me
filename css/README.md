Okaayy, so this is another thing I was misunderstanding about CSS.


I was thinking about it like in a typical program:
- Define variables at the top
- Use them in functions below

Realized this wasn't totally correct when trying to figure out how to handle structural + aesthetic themes.

My overall goal is to be able to import CSS files and swap around what the site looks
	like so that I don't need to worry as much about getting it perfect off the top.

Given that, the new structure I'm going to go with is this:


styles/
	structure/
		# these all get @layer structure {}
		stacked.css
	text/
		# these all get @layer text {}
		basic.css
	themes/
		# these all get @layer theme {}
		light.css
		dark.css

structure/stacked.css

- Defines things like div, section, table, etc. themeing
- Contains references to colours based on more generic names, i.e. "--fg-pop", "--bg", "--bg-structure"
- Each file represents a different way to lay out content in the page
	- i.e. flexbox vs grid, navbar hijinx, etc.
	- This can also contain multiple things, i.e.
		having an extra file just for a navbar setup

text.css

- Defines things like <p>, <a>, etc. How the text is going to behave for the most part
	- There is some overlap, i.e. I'd probably put the table header animation rules here, maybe. Who knows.
- Text will apply AFTER structure stuff, but before themes

themes.css

- Each file defines the core colours that are used
- This means that I can swap out the content easily

