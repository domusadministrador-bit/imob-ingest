"""Testes sem banco e sem baixar o CNEFE: montagem da entrada e do resultado."""

import math

import geocode


def test_build_frame_keeps_types_and_nulls():
    rows = [
        ("a", {"logradouro": "RUA REX", "numero": 100, "localidade": "CENTRO", "municipio": "ARARUAMA", "estado": "RJ"}),
        ("b", {"logradouro": "RUA A", "numero": None, "localidade": "", "municipio": "ARARUAMA", "estado": "RJ"}),
    ]
    df = geocode.build_frame(rows)
    assert df["id"].to_list() == ["a", "b"]
    assert df["numero"].to_list() == [100, None]
    assert df["localidade"].to_list() == ["CENTRO", None]


def test_to_result_keeps_fields_and_drops_nan():
    row = {"lat": -22.8, "lon": -42.3, "precisao": "numero", "desvio_metros": math.nan,
           "endereco_encontrado": "RUA REX, 100", "cod_setor": "3300209", "contagem_cnefe": 1.0,
           "tipo_resultado": "dn01", "outra_coluna": "ignorada"}
    res = geocode.to_result(row)
    assert res["precisao"] == "numero"
    assert res["desvio_metros"] is None
    assert "outra_coluna" not in res
    assert set(res) == set(geocode.RESULT_FIELDS)
