# Microsoft's Playwright image (Chromium, its system libraries and fonts).
# Keep the npm package version equal to the image tag; bump both together
# (Dependabot only bumps the image). Global npm packages land in
# /usr/local/lib on newer images, /usr/lib on older ones.
FROM mcr.microsoft.com/playwright:v1.66.1-noble
RUN npm install -g playwright@1.66.1 && npm cache clean --force
ENV NODE_PATH=/usr/local/lib/node_modules:/usr/lib/node_modules \
    HOME=/tmp
WORKDIR /ui
ENTRYPOINT ["node", "/ui/ui.js"]
