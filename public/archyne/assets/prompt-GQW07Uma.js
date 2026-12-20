var e={flowchart:{document:`flowchart TD
  a(["Ticket opened"]) --> b["Triage"]
  b --> s[("Ticket store")]
  s --> c(["Closed"])`,request:`send urgent tickets to on-call first, colour that step orange, and give the store a database icon`,answer:`flowchart TD
  a(["Ticket opened"]) --> u{"Urgent?"}
  u -- yes --> p["Page on-call"]
  u -- no --> b["Triage"]
  p --> b
  b --> s
  s@{ icon: "carbon:data-base", label: "Ticket store", pos: "t" }
  s --> c(["Closed"])
  style p fill:#f97316,color:#fff`,marks:[`Ticket`,`on-call`,`Triage`]},state:{document:`stateDiagram-v2
  [*] --> Draft
  Draft --> Published : publish
  Published --> [*]`,request:`add an Archived state after Published, and colour it grey`,answer:`stateDiagram-v2
  [*] --> Draft
  Draft --> Published : publish
  Published --> Archived : archive
  Archived --> [*]
  classDef old fill:#9ca3af,color:#fff
  class Archived old`,marks:[`Draft`,`Published`,`Archived`]},er:{document:`erDiagram
  AUTHOR {
    int id PK
    string name
  }`,request:`an author writes many books`,answer:`erDiagram
  AUTHOR {
    int id PK
    string name
  }
  BOOK {
    int id PK
    int author_id FK
    string title
  }
  AUTHOR ||--o{ BOOK : "writes"`,marks:[`AUTHOR`,`BOOK`]},class:{document:`classDiagram
  class Library {
    +string name
  }`,request:`a library holds many books; colour Book blue`,answer:`classDiagram
  class Library {
    +string name
  }
  class Book {
    +string title
    +borrow() bool
  }
  Library "1" --> "*" Book : holds
  style Book fill:#3b82f6,color:#fff`,marks:[`Library`]},sequence:{document:`sequenceDiagram
  actor C as Customer
  participant K as Kitchen
  C->>K: order a pizza`,request:`the kitchen confirms the order, and note that it bakes for ten minutes`,answer:`sequenceDiagram
  actor C as Customer
  participant K as Kitchen
  C->>K: order a pizza
  K-->>C: order confirmed
  Note right of K: bakes for ten minutes`,marks:[`Kitchen`,`pizza`]},architecture:{document:`architecture-beta
  group app(cloud)[App]
  service api(server)[API] in app`,request:`add a database the API writes to`,answer:`architecture-beta
  group app(cloud)[App]
  service api(server)[API] in app
  service store(database)[Store] in app
  api:R --> L:store`,marks:[`Store`]},c4:{document:`C4Context
  title Library
  Person(reader, "Reader")
  System(lib, "Catalogue")
  Rel(reader, lib, "Searches")`,request:`the catalogue sends reminders through an external mail service`,answer:`C4Context
  title Library
  Person(reader, "Reader")
  System(lib, "Catalogue")
  System_Ext(mail, "Mail service")
  Rel(reader, lib, "Searches")
  Rel(lib, mail, "Sends reminders via")`,marks:[`Catalogue`,`Reader`]},requirement:{document:`requirementDiagram
  requirement brew_time {
    id: "K-1"
    text: "The kettle shall boil one litre in under three minutes."
    risk: medium
    verifymethod: test
  }
  element heater {
    type: "block"
  }
  heater - satisfies -> brew_time`,request:`add a derived safety requirement for automatic shut-off, verified by a test case`,answer:`requirementDiagram
  requirement brew_time {
    id: "K-1"
    text: "The kettle shall boil one litre in under three minutes."
    risk: medium
    verifymethod: test
  }
  functionalRequirement auto_off {
    id: "K-2"
    text: "The kettle shall switch off when it boils dry."
    risk: high
    verifymethod: test
  }
  element heater {
    type: "block"
  }
  element dry_boil_test {
    type: "test case"
  }
  heater - satisfies -> brew_time
  auto_off - derives -> brew_time
  dry_boil_test - verifies -> auto_off`,marks:[`brew_time`,`heater`]}},t=`Change it so that:`,n=({kind:e,error:t})=>`That last answer did not parse as valid Mermaid (${t}). Reply again with only valid Mermaid, starting from a ${e} header.`,r=`That last answer was exactly the diagram already there. Reply again with an actual change to it, still valid Mermaid.`,i=`That last answer changed the example from earlier in this conversation, not the user's diagram. Start again from the user's diagram, shown in their last message, and change that.`;function a(t,n){let r=e[t.kind],i=o(t.kind,t.code,t.request);return[{role:`system`,content:`You draft Mermaid diagrams for the user of a local diagram editor. Reply with Mermaid code only: no prose, no code fences, no "here is". The first line must be a header for the kind of diagram asked of you. The user is looking at a diagram that is already written — shown below — and describes a change to it; edit what is there rather than rewriting from scratch, and keep ids the text refers to. The editor lays the diagram out itself, so say nothing about positions and write no %% graph comments.

Keep the icons and colours already in the document. Colour and icons have their own lines and forms, never brackets or arrows: use the forms the first exchange uses, and to colour something add a style or classDef line rather than changing the node.

House style, which the editor also enforces after you: give a step a shape that says what it is — a decision is {"..."}, a start or end is (["..."]), an input or output is [/"..."/] — and name nodes with short ids and quoted labels. Do not draw a node that only repeats its neighbour, and do not leave a diagram as one unbroken chain when a branch is what the request describes.

The first exchange is an example of the forms to use. It is not about the user's diagram: carry none of its nodes, labels or colours into your answer.`},{role:`user`,content:o(t.kind,r.document,r.request)},{role:`assistant`,content:r.answer},{role:`user`,content:n?`${i}\n\n${n}`:i}]}function o(e,n,r){return[`The open document is a ${e}. It looks like this:`,``,n.trim()||`(the diagram is empty)`,``,t,r].join(`
`)}export{r as a,n as i,e as n,a as o,i as r,t};