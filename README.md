- [ ] Convert markdown documents into html
- [ ] render templates and inserts markdown content
- [ ] build indexes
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
- [ ] Function to parse the md to html for individual posts. Then, integrate with the posts template.
- [ ] Work on the functions to parse out the html and stuff for other pages


# TODO at some point
- [ ] work on a theme for the site, start CSS :(
- [ ] buy a domain name i guess
- [ ] github actions stuff
- [ ] latest posts
- [ ] idk if this is possible but dynamic styling (not super important)
- [ ] change log page

templates:
home -> index.html
posts -> posts.html (for a list of posts)
post -> post.html (for individual posts)

