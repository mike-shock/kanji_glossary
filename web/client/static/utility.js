    function includeOuter(elementId, snippetURL) {
      fetch(snippetURL)
        .then(response => response.text())
        .then(htmlSnippet => {
            element = document.getElementById(elementId);
            element.innerHTML = htmlSnippet;
       });
    }

    function includeInner(elementId, snippetText) {      
      element = document.getElementById(elementId);
      element.innerHTML = snippetText;
    }

var finder = '<form><span>Search by</span> '+
      '<select id="column" name="find">'+
      '<option id="number">Number</option>'+
      '<option id="kanji">Kanji</option>'+
      '<option id="radical_no">Radical No</option>'+
      '<option id="on">On</option>'+
      '<option id="kun">Kun</option>'+
      '<option id="translation">Translation</option>'+
      '<option id="tags">Tags</option>'+
      '<option id="strokes">Strokes</option>'+
      '</select> = <input id="value" name="value" type="text" value="" size="8"/> '+
      '<input type="button" value="Find!" onclick="search();"/></form>';
