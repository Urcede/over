"use strict";

const danishMuseum = "https://en.natmus.dk/historical-knowledge/denmark/prehistoric-period-until-1050-ad/the-viking-age/";
const birka = "https://whc.unesco.org/en/list/741/";

const characters = [
  {
    id: "seafarer", year: "800", role: "Мореход", title: "Мореход из Норвегии",
    region: "Западное побережье Норвегии",
    intro: "В начале IX века корабль связывал прибрежные поселения и открывал путь через Северное море. Один и тот же мореход мог участвовать и в обмене товарами, и в набеге.",
    clothes: "Шерстяной плащ на металлической застёжке, туника и кожаные башмаки. Плотная ткань прикрывала плечи от ветра и брызг.",
    culture: "Знание приливов и берегов передавалось в плаваниях. Клинкерная обшивка из досок внахлёст позволяла строить сравнительно лёгкие суда.",
    distinction: "Его мир определяли сезонные походы и связи с исходной общиной. В отличие от позднейших переселенцев, он мог возвращаться домой после каждого плавания.",
    source: danishMuseum,
    gallery: [
      { title: "Корабль у берега", alt: "Деревянное судно под квадратным парусом у скалистого берега", caption: "Доски корпуса крепились внахлёст. Такой способ обшивки виден на сохранившихся северных судах." },
      { title: "Снасти в плавании", alt: "Руки моряка на свёрнутом канате у борта", caption: "Канаты помогали ставить парус и управлять им. Работа с ними требовала слаженности команды." },
      { title: "Плащ и застёжка", alt: "Грубый шерстяной плащ с круглой металлической застёжкой", caption: "Застёжка удерживала край плаща, а плотная шерсть прикрывала плечи на ветру." }
    ]
  },
  {
    id: "settler", year: "880", role: "Переселенка", title: "Переселенка в Йорке",
    region: "Йорвик, север Англии",
    intro: "После захвата Йорка скандинавским войском в 866 году город стал центром нового расселения. Здесь местные жители и приезжие жили рядом, торговали и перенимали ремесленные навыки.",
    clothes: "Рубаха, шерстяное платье на лямках и пара овальных фибул. Такой комплект известен по скандинавским находкам, но одежда жителей Йорка различалась.",
    culture: "Йоркские находки показывают город ремесленников. Жители работали с деревом, кожей и костью, а с соседями приходилось договариваться через языковые и культурные границы.",
    distinction: "В отличие от морехода, она строит жизнь в новом месте. Её история показывает, как походы перерастали в переселение и повседневное соседство.",
    source: "https://www.jorvikvikingcentre.co.uk/",
    gallery: [
      { title: "Улица Йорвика", alt: "Деревянные дома с уличными прилавками и прохожими", caption: "В жилых кварталах Йорка ремесло и торговля соседствовали с домами." },
      { title: "Овальные фибулы", alt: "Две овальные бронзовые застёжки и бусы на зелёной ткани", caption: "Парные фибулы крепили лямки платья. Между застёжками могли носить нити с бусами." },
      { title: "Мастерская кожевника", alt: "Кожаная обувь, обрезки кожи и ручные инструменты на верстаке", caption: "Кожаные находки из Йорка помогают восстановить форму обуви и работу с кожей." }
    ]
  },
  {
    id: "merchant", year: "950", role: "Купец", title: "Купец из Бирки",
    region: "Бирка, озеро Меларен",
    intro: "В X веке Бирка была торговым узлом в нынешней Швеции. Через неё шли товары, связывавшие Скандинавию с Балтикой и более далёкими рынками.",
    clothes: "Шерстяной кафтан, пояс и сумка. Привозные ткани и отделка могли подчёркивать достаток, но грубая шерсть оставалась практичной в дороге.",
    culture: "Складные весы и гирьки помогали оценивать серебро по весу. На торговых путях встречались ткани, стеклянные бусы и монеты из отдалённых регионов.",
    distinction: "Купец зависел от доверия партнёров, знания маршрутов и оценки серебра. Его история объясняет, почему одни и те же морские пути служили не только походам.",
    source: birka,
    gallery: [
      { title: "Пристань в Бирке", alt: "Деревянная пристань с лодками и грузами на берегу", caption: "По водным путям через озеро Меларен Бирка была связана с Балтийским морем." },
      { title: "Весы, гирьки и серебро", alt: "Двухчашечные весы, гирьки и кусочки серебра на столе", caption: "При расчёте по весу пригодны были и обрезки серебра. Весы позволяли оценить их вместе с целыми предметами." },
      { title: "Привозные товары", alt: "Стеклянные бусы, янтарь и свёртки шерстяной ткани", caption: "Материалы и украшения перемещались по торговым путям и могли несколько раз менять владельца." }
    ]
  },
  {
    id: "artisan", year: "980", role: "Ткачиха", title: "Ткачиха из Дании",
    region: "Датское поселение",
    intro: "Ткань требовала много ручной работы. Прежде чем сшить одежду, нужно было подготовить волокно, спрясть нить и соткать полотно.",
    clothes: "Шерстяное верхнее платье, застёжки и стеклянные бусы. Синий цвет мог получаться из растительных красителей. Комплект представляет один из возможных вариантов.",
    culture: "Пряслица и грузики ткацких станков помогают археологам распознать производство ткани. Текстиль служил и домашним нуждам, и обмену.",
    distinction: "В отличие от купца, который перевозил готовые вещи, ткачиха создаёт их. Её мастерство показывает, сколько времени и труда стояло за повседневной одеждой.",
    source: danishMuseum,
    gallery: [
      { title: "Ткацкий станок", alt: "Вертикальный станок с рядами подвешенных грузиков", caption: "Глиняные грузики натягивали нити основы. Даже когда дерево и ткань истлевали, грузики могли сохраниться." },
      { title: "Прядение шерсти", alt: "Руки мастерицы с веретеном и шерстяной нитью", caption: "Пряслице утяжеляло веретено и помогало поддерживать вращение, пока шерсть скручивалась в нить." },
      { title: "Цвет и фактура ткани", alt: "Клубки пряжи и образцы тканей приглушённых цветов", caption: "Цвет зависел от природного оттенка волокна и доступных красителей. На изображении показаны возможные оттенки." }
    ]
  },
  {
    id: "atlantic", year: "1020", role: "Путешественник", title: "Путешественник из Гренландии",
    region: "Северная Атлантика",
    intro: "К началу XI века скандинавские поселения существовали в Исландии и Гренландии. Следы построек в Л’Анс-о-Медоуз подтверждают присутствие скандинавов за Атлантикой.",
    clothes: "Плотный шерстяной плащ, капюшон и несколько слоёв ткани. Для дальнего перехода важна прежде всего защита от ветра и сырости.",
    culture: "Переходы связывали небольшие общины и зависели от запасов, состояния судна и короткого сезона плавания. Археология подтверждает, что скандинавы работали с железом на стоянке в Северной Америке.",
    distinction: "Герой ранней эпохи ходил вдоль европейских берегов. Здесь география иная: путь идёт через острова и поселения Северной Атлантики.",
    source: "https://whc.unesco.org/en/list/4/",
    gallery: [
      { title: "Грузовое судно", alt: "Деревянное судно в холодной бухте у гор", caption: "Вместительное судно было нужно для запасов и груза. В Северной Атлантике оно связывало небольшие поселения." },
      { title: "Постройки из дёрна", alt: "Низкие земляные и деревянные постройки на травянистом берегу", caption: "Следы построек в Л’Анс-о-Медоуз подтверждают скандинавское присутствие на Ньюфаундленде." },
      { title: "Вещи в дорогу", alt: "Шерсть, кожаные завязки и верёвка в деревянном сундуке", caption: "Одежду и запасные снасти требовалось держать под рукой и защищать от сырости." }
    ]
  },
  {
    id: "carpenter", year: "1100", role: "Плотник", title: "Плотник при церкви",
    region: "Скандинавия на рубеже XII века",
    intro: "К рубежу XII века в скандинавских землях укрепились христианские институты и королевская власть. Этот образ показывает, что происходило в послевикингской Скандинавии.",
    clothes: "Шерстяная туника, накидка и подвеска в форме креста. Ткани знакомы по более раннему периоду, а подвеска указывает на изменившуюся религиозную среду.",
    culture: "Плотники строили дома, суда и церкви. В Йеллинге курганы и рунические камни рядом с церковью показывают, как прежние формы памяти соседствовали с христианскими.",
    distinction: "Его ремесло продолжает старые традиции работы с деревом, но у мастера появляются новые заказчики и новые задачи. Так виден переход между эпохами.",
    source: "https://whc.unesco.org/en/list/697/",
    gallery: [
      { title: "Работа с деревом", alt: "Плотник обтёсывает деревянную балку", caption: "Знание свойств дерева оставалось важным при строительстве домов, судов и новых церковных зданий." },
      { title: "Деревянная церковь", alt: "Небольшая деревянная церковь на травянистом склоне", caption: "Во многих местах ранние церкви строили из дерева. Изображение показывает возможный облик небольшой постройки." },
      { title: "Руны и крест", alt: "Камень с резьбой и небольшая металлическая подвеска в форме креста", caption: "Рунические надписи продолжали использовать и после распространения христианства. В Йеллинге эти традиции встречаются в одном комплексе." }
    ]
  }
];

const fields = [
  ["clothes", "Одежда"],
  ["culture", "Культура и быт"],
  ["distinction", "Отличительные черты"]
];

const tablist = document.querySelector("#character-tabs");
const panel = document.querySelector("#character-panel");
const portrait = document.querySelector("#character-image");
const previous = document.querySelector("#previous-character");
const next = document.querySelector("#next-character");
const dialog = document.querySelector("#comparison");
const first = document.querySelector("#compare-first");
const second = document.querySelector("#compare-second");
const results = document.querySelector("#comparison-results");
const gallery = document.querySelector("#gallery-grid");
const viewer = document.querySelector("#gallery-viewer");
const viewerImage = document.querySelector("#gallery-viewer-image");
const viewerPosition = document.querySelector("#gallery-position");
const viewerTitle = document.querySelector("#gallery-viewer-title");
const viewerCaption = document.querySelector("#gallery-viewer-caption");
let activeIndex = 0;
let imageIndex = 0;

function element(tag, className, content) {
  const node = document.createElement(tag);
  if (className) node.className = className;
  if (content !== undefined) node.textContent = content;
  return node;
}

function portraitUrl(index) {
  return "/museum-assets/portrait-" + index + ".webp";
}

const tabs = characters.map((person, index) => {
  const button = element("button", "person-tab");
  button.type = "button";
  button.id = "tab-" + person.id;
  button.setAttribute("role", "tab");
  button.setAttribute("aria-controls", panel.id);

  const photo = element("span", "person-photo");
  const img = element("img");
  img.src = portraitUrl(index);
  img.alt = "";
  img.width = 512;
  img.height = 512;
  photo.append(img);

  const label = element("span", "person-label");
  label.append(element("span", "person-year", "ок. " + person.year), element("span", "person-role", person.role));
  button.append(photo, label);
  button.addEventListener("click", () => selectCharacter(index, { updateURL: true }));
  tablist.append(button);

  for (const select of [first, second]) {
    const option = element("option", "", person.year + " · " + person.role);
    option.value = String(index);
    select.append(option);
  }
  return button;
});

function characterFromURL() {
  const id = new URLSearchParams(location.search).get("person");
  return Math.max(0, characters.findIndex((person) => person.id === id));
}

function selectCharacter(index, { focus = false, updateURL = false } = {}) {
  const person = characters[index];
  activeIndex = index;
  for (const [tabIndex, tab] of tabs.entries()) {
    tab.setAttribute("aria-selected", String(tabIndex === index));
    tab.tabIndex = tabIndex === index ? 0 : -1;
  }

  panel.setAttribute("aria-labelledby", tabs[index].id);
  portrait.src = portraitUrl(index);
  portrait.alt = "Художественный портрет. " + person.title;
  document.querySelector("#character-era").textContent = "Около " + person.year + " года · " + person.region;
  document.querySelector("#character-name").textContent = person.title;
  document.querySelector("#character-intro").textContent = person.intro;
  for (const [key] of fields) document.querySelector("#fact-" + key).textContent = person[key];
  document.querySelector("#character-source").href = person.source;
  renderGallery(person);

  previous.disabled = index === 0;
  next.disabled = index === characters.length - 1;
  panel.hidden = false;

  if (updateURL && characterFromURL() !== index) {
    const url = new URL(location.href);
    url.searchParams.set("person", person.id);
    history.pushState(null, "", url);
  }

  if (focus) tabs[index].focus();
  const track = tablist.getBoundingClientRect();
  const card = tabs[index].getBoundingClientRect();
  if (card.left < track.left || card.right > track.right) {
    tablist.scrollLeft += card.left - track.left;
  }
}

tablist.addEventListener("keydown", (event) => {
  if (!event.target.matches('[role="tab"]')) return;

  const last = characters.length - 1;
  const destinations = {
    ArrowLeft: (activeIndex + last) % characters.length,
    ArrowRight: (activeIndex + 1) % characters.length,
    Home: 0,
    End: last
  };
  if (!Object.hasOwn(destinations, event.key)) return;

  event.preventDefault();
  selectCharacter(destinations[event.key], { focus: true, updateURL: true });
});

previous.addEventListener("click", () => {
  selectCharacter(activeIndex - 1, { updateURL: true });
  if (previous.disabled) next.focus();
});
next.addEventListener("click", () => {
  selectCharacter(activeIndex + 1, { updateURL: true });
  if (next.disabled) previous.focus();
});
window.addEventListener("popstate", () => selectCharacter(characterFromURL()));

function galleryUrl(person, index) {
  return "/museum-assets/gallery-" + person.id + "-" + (index + 1) + ".webp";
}

function renderGallery(person) {
  if (viewer.open) viewer.close();

  const cards = person.gallery.map((item, index) => {
    const figure = element("figure", "gallery-card");
    const button = element("button");
    button.type = "button";
    button.setAttribute("aria-label", "Увеличить: " + item.title);

    const image = element("img");
    image.src = galleryUrl(person, index);
    image.alt = item.alt;
    image.width = 768;
    image.height = 341;
    image.loading = "lazy";
    image.decoding = "async";
    const expand = element("span", "gallery-expand", "↗");
    expand.setAttribute("aria-hidden", "true");
    button.append(image, expand);
    button.addEventListener("click", () => {
      showGalleryImage(index);
      viewer.showModal();
    });

    const caption = element("figcaption");
    caption.append(element("strong", "", item.title), element("p", "", item.caption));
    figure.append(button, caption);
    return figure;
  });

  gallery.replaceChildren(...cards);
}

function showGalleryImage(index) {
  const person = characters[activeIndex];
  const count = person.gallery.length;
  imageIndex = (index + count) % count;
  const item = person.gallery[imageIndex];
  viewerImage.src = galleryUrl(person, imageIndex);
  viewerImage.alt = item.alt;
  viewerTitle.textContent = item.title;
  viewerCaption.textContent = item.caption;
  viewerPosition.textContent = "Иллюстрация " + (imageIndex + 1) + " из " + count + " · около " + person.year + " года";
}

document.querySelector("#gallery-previous").addEventListener("click", () => showGalleryImage(imageIndex - 1));
document.querySelector("#gallery-next").addEventListener("click", () => showGalleryImage(imageIndex + 1));
viewer.addEventListener("keydown", (event) => {
  if (event.key !== "ArrowLeft" && event.key !== "ArrowRight") return;
  event.preventDefault();
  showGalleryImage(imageIndex + (event.key === "ArrowLeft" ? -1 : 1));
});

function comparisonCard(index) {
  const person = characters[index];
  const card = element("article", "comparison-card");
  const image = element("img");
  image.src = portraitUrl(index);
  image.alt = "";
  image.width = 512;
  image.height = 145;
  const title = element("h3", "", person.year + " · " + person.role);
  const details = element("dl");

  for (const [key, label] of fields) {
    details.append(element("dt", "", label), element("dd", "", person[key]));
  }
  card.append(image, title, details);
  return card;
}

function renderComparison() {
  const grid = element("div", "comparison-grid");
  grid.append(comparisonCard(Number(first.value)), comparisonCard(Number(second.value)));
  results.replaceChildren(grid);

  for (const [select, other] of [[first, second], [second, first]]) {
    for (const option of select.options) option.disabled = option.value === other.value;
  }
}

document.querySelector("#open-comparison").addEventListener("click", () => {
  first.value = String(activeIndex);
  second.value = String((activeIndex + 1) % characters.length);
  renderComparison();
  dialog.showModal();
});
first.addEventListener("change", renderComparison);
second.addEventListener("change", renderComparison);

selectCharacter(characterFromURL());
