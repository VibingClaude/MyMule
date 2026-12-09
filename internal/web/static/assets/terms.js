"use strict";
// Terms of use and disclaimer shown in the web interface. Same text as the
// README ("Terms of use and disclaimer"); languages the interface doesn't
// have fall back to English. Bump TERMS_VERSION when the text changes, so
// it is shown again.
const TERMS_VERSION = "1";
const TERMS = {
  zh: {
    title: "使用条款与免责声明",
    intro: "使用 MyMule 即表示您同意以下条款。如果您不同意，请勿使用 MyMule。",
    items: [
      ["MyMule 是什么。", "MyMule 是一款免费、开源的下载工具，支持 eD2K / Kad 网络及 HTTP / HTTPS 直链下载。它仅作为客户端工具，不托管、不索引、不提供、不控制也不背书网络上的任何内容。"],
      ["仅限合法用途。", "您只能使用 MyMule 搜索、下载、共享或分发处于公有领域、采用允许分发的许可证（例如自由软件或知识共享协议）、由您本人拥有、已获得权利人授权，或您所在国家/地区法律允许下载和共享的内容。未经许可下载或共享受版权保护的材料在您所在地可能违法。"],
      ["由您自行承担责任。", "您对使用 MyMule 搜索、下载和共享的内容，以及遵守适用法律（版权、知识产权、隐私权等）承担全部责任。请注意，eD2K 是公共网络，其他用户可以看到您的 IP 地址和共享文件，默认情况下 MyMule 会共享您已完成的下载以及正在下载文件的已校验分块。"],
      ["无担保声明。", "MyMule 按“现状”提供，不附带任何形式的担保，详见 GNU 通用公共许可证第 15 条和第 16 条。"],
      ["免责声明。", "MyMule 的作者和贡献者不对软件的使用方式、其他用户在网络上共享的内容，或因使用本软件导致的任何损害、损失或法律后果承担责任。"],
      ["第三方服务。", "文件名和搜索结果来自网络上的其他用户。服务器、TMDB、Wikidata 以及 MyMule 连接的其他第三方服务各自有其使用条款；MyMule 与上述各方及任何权利人均无隶属或背书关系。"],
    ],
    outro: "本声明不构成法律建议。如果您不确定某项内容在您所在地区是否合法，请勿下载或共享。",
    accept: "我同意",
    decline: "不同意",
    close: "关闭",
    link: "使用条款",
  },
  en: {
    title: "Terms of use and disclaimer",
    intro: "By using MyMule you accept these terms. If you don't accept them, don't use MyMule.",
    items: [
      ["What MyMule is.", "MyMule is free, open-source software that connects to the public eD2K network and supports direct HTTP/HTTPS downloads. It is a tool: it doesn't host, index, provide, control or endorse any content found on that network."],
      ["Lawful use only.", "You may only use MyMule to search, download, share or distribute content that is in the public domain, that is released under a license that allows it (for example free software or Creative Commons works), that you own, that you have permission from the rights holder to use, or whose download and sharing is allowed by the laws of your country. Downloading or sharing copyrighted material without permission may be illegal where you live."],
      ["You are responsible.", "You alone are responsible for what you search, download and share with MyMule, and for complying with the laws that apply to you (copyright, intellectual property, privacy and others). Note that eD2K is a public network: other users can see your IP address and the files you share, and by default MyMule shares your completed downloads and the verified parts of the files you are downloading."],
      ["No warranty.", "MyMule is provided \"as is\", without warranty of any kind, as stated in the GNU General Public License (sections 15 and 16)."],
      ["No liability.", "The authors and contributors of MyMule are not responsible for how it is used, for the content other users share on the network, or for any damage, loss or legal consequence resulting from its use."],
      ["Third parties.", "File names and search results come from other users of the network. Servers, TMDB, Wikidata and any other services MyMule talks to have their own terms; MyMule is not affiliated with or endorsed by any of them, nor by any rights holder."],
    ],
    outro: "This text is not legal advice. If you are unsure whether something is allowed where you live, don't download or share it.",
    accept: "I accept",
    decline: "I don't accept",
    close: "Close",
    link: "Terms of use",
  },
  es: {
    title: "Condiciones de uso y aviso legal",
    intro: "Al usar MyMule aceptas estas condiciones. Si no las aceptas, no uses MyMule.",
    items: [
      ["Qué es MyMule.", "MyMule es software libre y de código abierto que se conecta a la red pública eD2K y admite descargas directas HTTP/HTTPS. Es una herramienta: no aloja, indexa, ofrece, controla ni respalda ningún contenido de esa red."],
      ["Solo para un uso legal.", "Solo puedes usar MyMule para buscar, descargar, compartir o distribuir contenido de dominio público, publicado con una licencia que lo permita (por ejemplo software libre u obras Creative Commons), que sea tuyo, para el que tengas permiso del titular de los derechos, o cuya descarga y compartición permitan las leyes de tu país. Descargar o compartir material protegido por derechos de autor sin permiso puede ser ilegal donde vives."],
      ["La responsabilidad es tuya.", "Solo tú eres responsable de lo que buscas, descargas y compartes con MyMule, y de cumplir las leyes que te afecten (derechos de autor, propiedad intelectual, privacidad y otras). Ten en cuenta que eD2K es una red pública: otros usuarios pueden ver tu dirección IP y los ficheros que compartes, y por defecto MyMule comparte tus descargas terminadas y las partes ya verificadas de lo que estás descargando."],
      ["Sin garantía.", "MyMule se ofrece \"tal cual\", sin garantía de ningún tipo, como indica la Licencia Pública General de GNU (secciones 15 y 16)."],
      ["Sin responsabilidad.", "Los autores y colaboradores de MyMule no son responsables del uso que se haga de él, del contenido que otros usuarios comparten en la red, ni de ningún daño, pérdida o consecuencia legal derivada de su uso."],
      ["Terceros.", "Los nombres de los ficheros y los resultados de búsqueda vienen de otros usuarios de la red. Los servidores, TMDB, Wikidata y cualquier otro servicio con el que MyMule se comunica tienen sus propias condiciones; MyMule no está afiliado a ninguno de ellos ni respaldado por ellos, ni por ningún titular de derechos."],
    ],
    outro: "Este texto no es asesoramiento legal. Si no estás seguro de si algo está permitido donde vives, no lo descargues ni lo compartas.",
    accept: "Acepto",
    decline: "No acepto",
    close: "Cerrar",
    link: "Condiciones de uso",
  },
};
