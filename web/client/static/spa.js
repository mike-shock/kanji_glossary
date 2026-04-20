    function reloadList() {
      url = "http://localhost:2525/api/v1/list?sort=" + sort + "&order=" + order;
      REST(url);
    }

    function setOrder(column) {
      url = "http://localhost:2525/api/v1/list?sort=" + column;
      if (order == "ASC") {
        order = "DESC";
      } else {
        order = "ASC";
      }
      url += "&order=" + order;
      REST(url);
    }

    function getOne(number) {
      previous_page = current_page;
      url = "http://localhost:2525/api/v1/one?number=" + number;
      REST(url);
    }

    function updateList(page) {
      document.getElementById("one").hidden = true;
      document.getElementById("list").hidden = false;

      let first = 0;
      let last = kanji_list.length;
      if (page == -1) {
        first = 0;
        last = page_size;
        last_page = Math.ceil(kanji_list.length / page_size);
        page = 0;
        current_page = 0;
      }
      if (page >= 0) {
        first = Math.min(page * page_size, kanji_list.length-1);
        last = Math.min(first + page_size, kanji_list.length);
      }
      if (page == last_page) {
        first = (page-1) * page_size;
      }

      if (kanji_list.length == 0) {
        first = 0;
        last = 0;
      }
//- alert(page+'|'+first+'-'+last+' '+page_size+' '+kanji_list.length);
      let table = '<table>' +
        '<tbody><tr>' +
        '<td><a id="number" href="#" onclick="setOrder(\'number\');">号 No</a></td>' +
        '<td>漢字 <span class="bold">Kanji</span></td>' +
        '<td><a id="radical_no" href="#" onclick="setOrder(\'radical_no\');">意符 <span class="bold">Radical No</span></a></td>' +
        '<td>音 <span class="bold">On</span></td>' +
        '<td>訓 <span class="bold">Kun</span></td>' +
        '<td>訳 <span class="bold">Translation</span></td>' +
        '<td>冊 <span class="bold">Book</span></td>' +
        '<td><a id="strokes" href="#" onclick="setOrder(\'strokes\');">字画 <span class="bold">Strokes</span></a></td>' +
        '</tr>';
      for (i = first; i < last; i++) {
        one = kanji_list[i];
        table += '<tr>' + 
          '<td><span>'+one.Number+'</span></td>' +
          '<td><a href="#" onclick="getOne('+one.Number+');"><span class="big">'+one.Ji+'</span></a></td>' +
          '<td><span>'+one.RadicalNo+'</span></td>' +
          '<td><span>'+one.On+'</span></td>' +
          '<td><span>'+one.Kun+'</span></td>' +
          '<td><span>'+one.Translation+'</span></td>' +
          '<td><span>'+one.Book+'</span></td>' +
          '<td><span>'+one.Strokes+'</span></td></tr>';
      }
      table += '</tbody></table>'
      let list = document.getElementById("list");
      list.innerHTML = table;

      if (isNaN(last)) { last = 0; }

      showMessage("Found " + last + " line(s) on " + last_page + " page(s).");
      document.getElementById('current_page').innerHTML = (page >= last_page) ? last_page : page+1;
    }

    function updateOne() {
      document.getElementById("one").hidden = false;
      document.getElementById("list").hidden = true;

      number = document.getElementById('number');
      number.innerHTML = result.Number;

      ji = document.getElementById('ji');
      ji.innerHTML = result.Ji;

      on = document.getElementById('on');
      on.innerHTML = result.On;

      kun = document.getElementById('kun');
      kun.innerHTML = result.Kun;

      translation = document.getElementById('translation');
      translation.innerHTML = result.Translation;

      examples = document.getElementById('examples');
      examples.innerHTML = result.Samples;

      tags = document.getElementById('tags');
      tags.innerHTML = result.Tags;

      radical_no = document.getElementById('radical_no');
      radical_no.innerHTML = result.RadicalNo;

      strokes = document.getElementById('strokes');
      strokes.innerHTML = result.Strokes;

      showMessage("");
    }

    function pager(direction) { 
      let page = current_page; 
      if (direction == "first") {
        page = 0;
      }
      if (direction == "previous") {
        page = (page <= 0) ? 0 : page-1;

      }
      if (direction == "next") {
        page = (page >= last_page) ? last_page : page+1;

      }
      if (direction == "last") {
        page = last_page;
      }
      current_page = page;
      updateList(current_page);

      return false;
    }

    function search() {
      let column = document.getElementById("column").value;
      let value = document.getElementById("value").value;
      let url = "http://localhost:2525/api/v1/filter?"+column+"="+value;
      REST(url);
    }

    function showMessage(message) {
      let messages = document.getElementById("messages");
      messages.innerHTML = message;
    }

    function backToList() {
      current_page = previous_page;
//- alert(result.Number + "|" + current_page + ">" + kanji_list.length);
      updateList(current_page);
    }

