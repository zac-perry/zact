- [x] Convert markdown documents into html
- [x] render templates and inserts markdown content
- [ ] automate deployment with github actions

NOTE: Add format / template for the actual markdown posts maybe
- Needs the yaml header thing, etc. Provide an obsidian template for this
inspiration: 
- [https://codingwithsphere.com/](sphere)
- [https://codingchallenges.fyi/challenges/challenge-ssg](coding challenges)
- [https://isak.me/](isak.me)

## Structure
main.go -- most of the code 
public/ 
    - All sub dir for paths and html files to render 
    - posts/
    - projects/
    - tags/

templates/
    - all html templates

content/
    - markdown files in specified sub directories
    - posts/ etc

static/
    - images
    - css

# TODO next: 
- [x] Function to parse the md to html for individual posts. Then, integrate with the posts template.
- [x] Work on the functions to parse out the html and stuff for other pages

# TODO at some point
- [x] work on a theme for the site, start CSS :(
- [ ] github actions stuff
- [x] add a latest posts page
- [x] Add a project page
- [x] Add an about page
- [x] add a change log page
- [ ] buy a domain name i guess
- [ ] Actually populate the about page, projects page, changelog, etc.

