https://hypermedia.systems/book/contents/
# What's next?

Okay, so the immediate next thing I want to do is get the frontpage looking not garbage
and making it something slightly useful. I'm thinking to add links to w3 schools html
page, js, & css so that I can actually use it for something immediately.

Stage 1:

- Make dashboard pretty enough that I'm not sad
	- Good enough
- Make a JS widgets
	- Go over W3schools HTML and CSS a bit
		- Want to do below, make a big ol clock that covers the background
	- Date + Time readout
	- Display live hour/minute/second
		- Click to show/hide
		- Timer setting
- Stub links to FileShare, Journal, Health, Book Club, Library Checkout, Gym, etc.

Stage 2:

- Make an actually helpful folder
- Load bloom up into the python one



Okaaay, so what I'm learning is that I should be structuring it kind of like:

Section
	Headers
	Divs sorting content
Next Section

Then tags can help to organize everything and let me jump around
Then I'll use CSS classes to automate the looks so I don't need to actually do much
of that myself

Can use iframes to open portals to things like the file browser!

Next things I've got to figure out are integrating scripts and javascript better and
using HTML forms more seamlessly (Also making my own re-usable forms) and swapping out
page content/pulling up popups and all that jazz.


# ACTUALLY USEFUL THING

Okay, so I want to make a recipe/meal planner

Needs to have:
- 3 week planner/viewer
	- ability to scroll up and down to see past and future
- Recipe Cards + Editor
	- Total ingredients list
	- Nested recipes (i.e. "sofrito" -> Carrot/Celery/Onion)
	- Variations on a theme
		- Swapping chicken for pork tenderloin in a recipe,
		- swapping spice mixes, etc.
	- Staged Instructions (optional non-blocking ingredients breakdown)
	- Support for one-off/non-official recipes (i.e. for when random food enters the
		house that might be a once ever thing)
		- This could just be a screenshot or a barcode or something
- Grocery List
	- Reads and combines ingredients lists from all recipes for week X, spits out the
		grocery list for that week


Core things I want to do:
1. Treat recipes as ingredients
	- Looking at the pork tenderloin example, the miso maple marinade on pork isn't a
		complete meal, but it's a good start.

	- Maybe it's based on "Meals" (made of "Ingredients" which can be "Recipes")
		- meals are a set of "Recipes" or "Ingredients"

	Examples would be:
	Meal: 3M Pork Tenderloin + Carrots and Potatoes
		Ingredients:
			3M Marinade (Recipe)
			Pork Tenderloin
			Steamed Carrots (Recipe)
			Roasted Potatoes (Recipe)
			Gravy



Just was talking to Miranda about this. Meals can be either very broad or specific.

I.e. Chicken tortilla soup is specific, Tray bake is broad.

Ingredients and Recipes are tagged with descriptors (i.e. Spice Mix vs Marinade vs Root Vegetable vs Raw Protein). Meals and recipes can make use of these descriptors.

Chicken Tortilla Soup:
	- Shredded Chicken
	- One of Black Beans, White Beans*
	- Taco Spice Mix
	- Onion
	- One of Pezzetoni*, Crushed Tomatoes

Tray Bake:
	- Lean Protein
	- Spice Mix or Marinade
	- One or more Roasted Vegetables (Default Carrot + Potato)
	- Optionally Pan Drippings Sauce
	- Optionally 

These are all pretty nebulous so far, and serve as descriptions of and instructions to
make food. The last component, the meal plan, is a continuous 3 week cycle which lists
out our slightly determined selection and handles setting up the grocery list

The Grocery List is going to present the food we KNOW we need for the week, as well
 as the decisions that need to be made (or the default decisions that have been made)

I.e. For this week (Tray Bake), you need (Lean Protein) and (other thing)
	Then it's up to you to decide what those things look like


# Structure Notes

- Header identifies the website + Section
- Collapsible left nav table, will be a library style flow box
	- Maybe make this a bell you ring
	- Ring the bell, person drags out the menu
	- Hover a book to see the contents
	- Can pad out the links with random cool stuff that I find
		- i.e. maevyn codes, code like it's 19

# Okay, so I think this has come to a crossroads

My two options:

1. Stick with static HTML
2. Add in a backend server


If I stick with a static HTML website, the main benefit is that it's pretty quick and easy to just go and generate the content that I want to generate

The main downside is that I can't go and add the rest of the content that I want to add very easily at all.

Having said that, I think the only things that really matter for this are the features that I am going to be using. Maybe it makes sense to, for now, just leave this temporary reading list up and have a later phase cover prompting me to actually



ODKAAAAAY, got it

so we use HTML and HTMX to write the actual content for the webpage, raw dogging the HTML is fine. It's the reviews/other things that will involve sending requests to the server

For now I'll set up a test go server which just returns a tiny html stub at /test, that'll be responsible for proving that I have text templating working, and proving that I can do the HTMX thing with the go backend


This also means that all that structurizr work is kinda overcomplicated. But I won't
worry about fixing that just yet. Long term I may well proceed with it. I just want
to get most of this ready and good first.


For now, the next step is to do the first go templating test
