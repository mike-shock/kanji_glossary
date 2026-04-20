    function setOrder(column) {
      const queryString = window.location.search;
      const urlParams = new URLSearchParams(queryString);
      const sort = urlParams.get('sort');
      const order = urlParams.get('order');
      const link = document.getElementById(column);
      orderNew = "";

      if (order == "ASC") {
        orderNew = "DESC";
      } else {
        orderNew = "ASC";
      }
      link.href = "/kanji?sort=" + column + "&order=" + orderNew;
      window.location.href = link.href;
    }

    function search() {
      column = document.getElementById("column").value;
      value = document.getElementById("value").value;      
      link = "/kanji?find=" + column + "&value=" + value;
      window.location.href = link;      
    }

    function pager(direction) { 
      const queryString = window.location.search;
      const urlParams = new URLSearchParams(queryString);
      let sort = urlParams.get('sort');
      let order = urlParams.get('order');
      sort = (sort === null) ? "number" : sort;
      order = (order === null) ? "ASC" : order;
      link = "/kanji?sort=" + sort + "&order=" + order;
      let page = urlParams.get('page');
      if (page === null) {
        page = 1;
      } else {
        page = parseInt(page, 10); 
      }
      if (direction == "previous") {
        page = (page <= 0) ? 1 : page-1;        
      }
      if (direction == "next") {
        page = (page > last_page) ? last_page : page+1;
      }
      if (direction == "last") {
        page = last_page;
      }
      link += "&page=" + page;

      window.location.href = link;
    }

    function pages() {
      const queryString = window.location.search;
      const urlParams = new URLSearchParams(queryString);
      const p = urlParams.get('page');
      current_page = p;
      document.getElementById("current_page").innerHTML = current_page;

      return;
      const container = document.getElementById("pages");
      let html = "";
      for (i = 1; i <= last_page; i++) {
        html += " <a href='/kanji?page="+i+"'>" + i + "</a> ";
      }
      container.innerHTML = html;

      let find = urlParams.get('find');
      document.getElementById("navigation").hidden = (find === null) ? false : true;

    }
