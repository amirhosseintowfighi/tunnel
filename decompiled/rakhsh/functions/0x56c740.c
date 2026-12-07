// rea decompile_all
// name: pxcloud-next/internal/entitlement::pxcloud-next/internal/entitlement.canonical.func1
// address: 0x56c740
// body: available
// range: 0x56c740-0x56cfe7 inclusive
// non_contiguous: false
// provider: Ghidra 12.2 (ghidra)
// analysis_profile: 8de6b46d1f2a34184bf517fcde9890fb047072c2755489493353ae0a500eecee
// limitations: The session serves operations only after Ghidra reports default auto-analysis complete; incomplete analysis does not expose partial results.; Ghidra Program checkpoint mode is disabled: closing discards metadata edits; original executable bytes are unchanged. For stock ELF/PE/Mach-O on Linux/macOS, set REA_GHIDRA_CHECKPOINT_DIR to a private absolute directory before starting REA (restart MCP after changing its startup environment).; Cancelling an active Ghidra read request stops only that request when Ghidra answers it within 2000 ms, as a decompilation does (REA_GHIDRA_CANCEL_GRACE_MS, default). Cancelling an active edit (annotate_native_function, define_native_data_types, set_address_name, set_addresses_names), or a read Ghidra does not answer in time, terminates the ephemeral database and discards session annotations; the selected target remains open and the next provider query imports the original artifact again.; Default-space addresses use lowercase 0x-prefixed hexadecimal; other address spaces use <percent-encoded-space>:0x<hex>.; Known provider defect ghidra-9996 (jump-table-flow-references-omitted): Ghidra 12.2 can omit jump-table flow references and emit incorrect decompiler output for clang -O0 x86-64 switches whose case labels start above zero. Upstream issue https://github.com/NationalSecurityAgency/ghidra/issues/9996 is closed by c93917a622211349998f641de54cfdbe0e0e5bee, milestone 12.2.1, which is not yet released. This limitation is recorded for parsed 12.2 releases whose patch is below 12.2.1, including a zero patch and a suffix, and clears on 12.2.1. REA's verified switch lane compiles with -O2 and does not cover this shape.; Pseudocode is Ghidra decompiler output, not original source and not text-equivalent to Hopper output.; External functions and functions without an analyzable body return null; other decompiler failures remain explicit.
// pseudocode: provider-specific; not original source


/* WARNING: Removing unreachable block (ram,0x0056ce52) */
/* Golang function info: {@address 00a2a390 "Flags: []"}
   Golang source: pxcloud-next/internal/entitlement/entitlement.go:31
   Golang stacktrace signature: func pxcloud-next/internal/entitlement.canonical.func1(struct? {8,
   8}) ???
   Golang signature [params_missing, return_info_missing, closure]: func(.context, ???) ??? */

undefined1  [16]
pxcloud-next/internal/entitlement::pxcloud_next_internal_entitlement_canonical_func1
          (_closure *_context)

{
  uint uVar1;
  uint uVar2;
  string s;
  char cVar3;
  internal_abi_MapType *in_RAX;
  errors_errorString *peVar4;
  int iVar5;
  unsafe_Pointer pvVar6;
  undefined8 *puVar7;
  char *pcVar8;
  string *psVar9;
  int extraout_RCX;
  uint32 val;
  uint32 val_00;
  char *oldCap;
  internal_runtime_maps_Map *in_RBX;
  int iVar10;
  string *extraout_RBX;
  uintptr uVar11;
  undefined8 extraout_R10;
  undefined8 uVar12;
  internal_runtime_maps_groupReference iVar13;
  internal_runtime_maps_Map *piVar14;
  string val_01;
  string sVar15;
  undefined1 auVar16 [16];
  undefined1 auVar17 [16];
  string s_00;
  io_Writer w;
  io_Writer w_00;
  string val_02;
  multireturn_int64_error_ mVar18;
  __string _Var19;
  string sVar20;
  string sVar21;
  string sVar22;
  string sVar23;
  string format;
  string format_00;
  string ky;
  __any a;
  __any a_00;
  multireturn_int32_int_ mVar24;
  internal_abi_MapType *piStack0000000000000008;
  internal_runtime_maps_Map *piStack0000000000000010;
  uint8 local_226 [32];
  char local_206;
  char local_205;
  uint32 local_204;
  int local_200;
  uintptr local_1f8;
  uintptr local_1f0;
  uintptr local_1e8;
  char *local_1e0;
  char *local_1d8;
  int local_1d0;
  uintptr local_1c8;
  char *local_1c0;
  int local_1b8;
  int local_1b0;
  char *local_1a8;
  char *local_1a0;
  string *local_198;
  char *local_190;
  char *local_188;
  string *local_180;
  char *local_178;
  undefined8 local_170;
  int local_168;
  string local_160;
  internal_runtime_maps_groupReference local_150;
  internal_runtime_maps_Map *piStack_148;
  internal_abi_ITab *local_140;
  bytes_Buffer *pbStack_138;
  internal_runtime_maps_groupReference local_130;
  internal_runtime_maps_Map *piStack_128;
  uint local_120;
  internal_runtime_maps_Map *piStack_118;
  internal_runtime_maps_groupReference local_110;
  internal_runtime_maps_Map *piStack_108;
  internal_runtime_maps_groupReference local_100;
  internal_runtime_maps_Map *piStack_f8;
  internal_runtime_maps_groupReference local_f0;
  internal_runtime_maps_Map *piStack_e8;
  undefined1 local_e0 [64];
  internal_runtime_maps_groupReference local_a0;
  internal_runtime_maps_Map *piStack_98;
  internal_runtime_maps_groupReference local_90;
  internal_runtime_maps_Map *piStack_88;
  internal_runtime_maps_groupReference local_80;
  internal_runtime_maps_Map *piStack_78;
  internal_runtime_maps_groupReference local_70;
  internal_runtime_maps_Map *piStack_68;
  internal_runtime_maps_groupReference local_60;
  internal_runtime_maps_Map *piStack_58;
  string *local_50;
  string *local_48;
  string local_40;
  internal_runtime_maps_groupReference local_30;
  internal_runtime_maps_Map *piStack_28;
  bytes_Buffer *local_20;
  _closureF *local_18;
  bytes_Buffer *local_10;
  
  iVar13.data = (internal_abi_MapType *)0x0;
  piVar14 = (internal_runtime_maps_Map *)0x0;
  piStack0000000000000008 = in_RAX;
  piStack0000000000000010 = in_RBX;
  while (&local_1e8 <= CURRENT_G.stackguard0) {
    runtime::runtime_morestack();
  }
  local_10 = (bytes_Buffer *)_context[1].F;
  if (piStack0000000000000008 == (internal_abi_MapType *)0x0) {
    sVar23.len = 4;
    sVar23.str = "null";
    bytes::bytes___Buffer__WriteString(local_10,sVar23);
LAB_0056caef:
    return ZEXT816(0);
  }
  local_18 = _context[2].F;
  switch((piStack0000000000000008->Type).Hash >> 4 & 7) {
  case 0:
    if (piStack0000000000000008 ==
        (internal_abi_MapType *)&encoding/json::encoding_json_Number___String_type) {
      local_188 = (char *)piStack0000000000000010->used;
      local_1e8 = piStack0000000000000010->seed;
      s.str = (char *)piStack0000000000000010->used;
      s.len = piStack0000000000000010->seed;
      mVar18 = strconv::strconv_ParseInt(s,10,0x40);
      if (mVar18.~r1.tab != (error_itab *)0x0) {
        peVar4 = runtime::runtime_newobject(&errors::errors_errorString___Struct_type.Type);
        (peVar4->s).len = 0x1a;
        (peVar4->s).str = &DAT_00827677;
        auVar17._8_8_ = peVar4;
        auVar17._0_8_ = &errors::_errors_errorString__implements__error__itab;
        return auVar17;
      }
      sVar20.len = local_1e8;
      sVar20.str = local_188;
      bytes::bytes___Buffer__WriteString(local_10,sVar20);
      goto LAB_0056caef;
    }
    break;
  case 2:
    if (piStack0000000000000008 == &map_string_interface______Map_type) {
      if (piStack0000000000000010 == (internal_runtime_maps_Map *)0x0) {
        local_1a8 = (char *)0x0;
      }
      else {
        local_1a8 = (char *)piStack0000000000000010->used;
      }
      if (local_1a8 < (char *)0x3) {
        local_180 = &local_160;
        local_160.str = iVar13.data;
        local_160.len = (int)piVar14;
        local_150.data = iVar13.data;
        piStack_148 = piVar14;
      }
      else {
        _Var19 = runtime::runtime_makeslice(&string___String_type,0,(int)local_1a8);
        local_180 = _Var19.array;
      }
      local_e0._0_8_ = iVar13.data;
      local_e0._8_8_ = piVar14;
      local_e0._16_8_ = iVar13.data;
      local_e0._24_8_ = piVar14;
      local_e0._32_8_ = iVar13.data;
      local_e0._40_8_ = piVar14;
      local_e0._48_8_ = iVar13.data;
      local_e0._56_8_ = piVar14;
      local_a0.data = iVar13.data;
      piStack_98 = piVar14;
      local_90.data = iVar13.data;
      piStack_88 = piVar14;
      runtime::runtime_mapIterStart
                (&map_string_interface______Map_type,piStack0000000000000010,
                 (internal_runtime_maps_Iter *)local_e0);
      cVar3 = '\0';
      pcVar8 = (char *)0x0;
      oldCap = local_1a8;
      while ((internal_abi_MapType *)local_e0._0_8_ != (internal_abi_MapType *)0x0) {
        _Var19.len = pcVar8 + 1;
        uVar12 = *(undefined8 *)local_e0._0_8_;
        uVar11 = *(uintptr *)(local_e0._0_8_ + 8);
        if (oldCap < _Var19.len) {
          local_205 = cVar3;
          local_1c8 = uVar11;
          local_170 = uVar12;
          if ((((int)_Var19.len < 3) && (cVar3 == '\0')) && (pcVar8 == (char *)0x0)) {
            local_180 = &local_40;
            oldCap = (char *)0x2;
            cVar3 = '\x01';
            local_40.str = iVar13.data;
            local_40.len = (int)piVar14;
            local_30.data = iVar13.data;
            piStack_28 = piVar14;
          }
          else {
            _Var19 = runtime::runtime_growslice
                               (local_180,(int)_Var19.len,(int)oldCap,1,&string___String_type);
            oldCap = (char *)_Var19.cap;
            _Var19.len = (char *)_Var19.len;
            local_180 = _Var19.array;
            uVar11 = local_1c8;
            uVar12 = local_170;
            cVar3 = local_205;
          }
        }
        iVar5 = (int)(_Var19.len + -1) * 0x10;
        local_180[(int)(_Var19.len + -1)].len = uVar11;
        local_206 = cVar3;
        local_1e0 = _Var19.len;
        local_1d8 = oldCap;
LAB_0056cd4f:
        *(undefined8 *)((int)&local_180->str + iVar5) = uVar12;
        runtime::runtime_mapIterNext((internal_runtime_maps_Iter *)local_e0);
        pcVar8 = local_1e0;
        oldCap = local_1d8;
        cVar3 = local_206;
      }
      _Var19.len = (int)pcVar8;
      _Var19.array = local_180;
      _Var19.cap = (int)oldCap;
      local_1e0 = pcVar8;
      local_50 = local_180;
      sort::sort_Strings(_Var19);
      bytes::bytes___Buffer__WriteByte(local_10);
      iVar5 = 0;
      psVar9 = local_50;
      while (iVar5 < (int)local_1e0) {
        local_178 = psVar9->str;
        local_1d0 = psVar9->len;
        local_1b8 = iVar5;
        local_48 = psVar9;
        if (0 < iVar5) {
          bytes::bytes___Buffer__WriteByte(local_10);
        }
        val_02.len = local_1d0;
        val_02.str = local_178;
        pvVar6 = runtime::runtime_convTstring(val_02);
        auVar17 = (*(code *)**(undefined8 **)local_18)(&string___String_type,pvVar6);
        if (auVar17._0_8_ != 0) {
          return auVar17;
        }
        bytes::bytes___Buffer__WriteByte(local_10);
        ky.len = local_1d0;
        ky.str = local_178;
        puVar7 = runtime::runtime_mapaccess1_faststr
                           (&map_string_interface______Map_type,piStack0000000000000010,ky);
        auVar17 = (*(code *)**(undefined8 **)local_18)(*puVar7,puVar7[1]);
        if (auVar17._0_8_ != 0) {
          return auVar17;
        }
        psVar9 = local_48 + 1;
        iVar5 = local_1b8 + 1;
      }
      bytes::bytes___Buffer__WriteByte(local_10);
      goto LAB_0056caef;
    }
    break;
  case 3:
    if (piStack0000000000000008 == (internal_abi_MapType *)&string___String_type) {
      local_190 = (char *)piStack0000000000000010->used;
      local_1f0 = piStack0000000000000010->seed;
      pbStack_138 = runtime::runtime_newobject(&bytes::bytes_Buffer___Struct_type.Type);
      local_140 = &bytes::_bytes_Buffer__implements__io_Writer__itab;
      local_120 = (uint)iVar13.data & 0xffffffffffffff00;
      val_01.len = local_1f0;
      val_01.str = local_190;
      local_130.data = iVar13.data;
      piStack_128 = piVar14;
      piStack_118 = piVar14;
      local_110.data = iVar13.data;
      piStack_108 = piVar14;
      local_100.data = iVar13.data;
      piStack_f8 = piVar14;
      local_f0.data = iVar13.data;
      piStack_e8 = piVar14;
      local_20 = pbStack_138;
      runtime::runtime_convTstring(val_01);
      auVar17 = encoding/json::encoding_json___Encoder__Encode(&local_140);
      if (auVar17._0_8_ != 0) {
        return auVar17;
      }
      if (local_20 == (bytes_Buffer *)0x0) {
        sVar15.len = 5;
        sVar15.str = "<nil>";
      }
      else {
        uVar1 = (local_20->buf).len;
        uVar2 = local_20->off;
        if (uVar1 < uVar2) {
          runtime::runtime_panicBounds();
          iVar5 = extraout_RCX;
          local_180 = extraout_RBX;
          uVar12 = extraout_R10;
          goto LAB_0056cd4f;
        }
        sVar15 = runtime::runtime_slicebytetostring
                           (&local_226,
                            (local_20->buf).array +
                            ((int)(uVar2 - (local_20->buf).cap) >> 0x3f & uVar2),uVar1 - uVar2);
      }
      local_200 = sVar15.len;
      local_1a0 = sVar15.str;
      if ((local_200 != 0) && (local_1a0[local_200 + -1] == '\n')) {
        local_200 = local_200 + -1;
      }
      pcVar8 = (char *)0x0;
      while ((int)pcVar8 < local_200) {
        if ((byte)local_1a0[(int)pcVar8] < 0x80) {
          mVar24.~r1 = (int)(pcVar8 + 1);
          mVar24.~r0 = (dword)(byte)local_1a0[(int)pcVar8];
        }
        else {
          s_00.len = local_200;
          s_00.str = local_1a0;
          mVar24 = runtime::runtime_decoderune(s_00,(int)pcVar8);
        }
        local_1a8 = (char *)mVar24.~r1;
        val = mVar24.~r0;
        if ((sdword)val < 0x7f) {
          bytes::bytes___Buffer__WriteRune(local_10);
        }
        else if ((sdword)val < 0x10000) {
          local_80.data = iVar13.data;
          piStack_78 = piVar14;
          piStack_78 = runtime::runtime_convT32(val);
          local_80.data = &int32___Int32_type;
          w_00.data = local_10;
          w_00.tab = (io_Writer_itab *)&bytes::_bytes_Buffer__implements__io_Writer__itab;
          format_00.len = 6;
          format_00.str = "\\u%04x";
          a_00.len = 1;
          a_00.array = (any *)&local_80;
          a_00.cap = 1;
          fmt::fmt_Fprintf(w_00,format_00,a_00);
        }
        else {
          if ((sdword)val < 0x110000) {
            val_00 = ((dword)(val - 0x10000) >> 10 & 0x3ff) + 0xd800;
            local_204 = (val - 0x10000 & 0x3ff) + 0xdc00;
          }
          else {
            val_00 = 0xfffd;
            local_204 = 0xfffd;
          }
          local_70.data = iVar13.data;
          piStack_68 = piVar14;
          local_60.data = iVar13.data;
          piStack_58 = piVar14;
          piStack_68 = runtime::runtime_convT32(val_00);
          local_70.data = &int32___Int32_type;
          piStack_58 = runtime::runtime_convT32(local_204);
          local_60.data = &int32___Int32_type;
          w.data = local_10;
          w.tab = (io_Writer_itab *)&bytes::_bytes_Buffer__implements__io_Writer__itab;
          format.len = 0xc;
          format.str = "\\u%04x\\u%04x";
          a.len = 2;
          a.array = (any *)&local_70;
          a.cap = 2;
          fmt::fmt_Fprintf(w,format,a);
        }
        pcVar8 = local_1a8;
      }
      goto LAB_0056caef;
    }
    break;
  case 4:
    if (piStack0000000000000008 == (internal_abi_MapType *)&bool___Bool_type) {
      if (*(char *)&piStack0000000000000010->used == '\0') {
        sVar22.len = 5;
        sVar22.str = "false";
        bytes::bytes___Buffer__WriteString(local_10,sVar22);
      }
      else {
        sVar21.len = 4;
        sVar21.str = "true";
        bytes::bytes___Buffer__WriteString(local_10,sVar21);
      }
      goto LAB_0056caef;
    }
    break;
  case 7:
    if (piStack0000000000000008 == (internal_abi_MapType *)&__interface______Slice_type) {
      local_198 = (string *)piStack0000000000000010->used;
      local_1f8 = piStack0000000000000010->seed;
      bytes::bytes___Buffer__WriteByte(local_10);
      iVar5 = 0;
      psVar9 = local_198;
      while (iVar5 < (int)local_1f8) {
        iVar10 = psVar9->len;
        pcVar8 = psVar9->str;
        local_1b0 = iVar5;
        local_48 = psVar9;
        if (0 < iVar5) {
          local_1c0 = psVar9->str;
          local_168 = psVar9->len;
          bytes::bytes___Buffer__WriteByte(local_10);
          iVar10 = local_168;
          pcVar8 = local_1c0;
        }
        auVar17 = (*(code *)**(undefined8 **)local_18)(pcVar8,iVar10);
        if (auVar17._0_8_ != 0) {
          return auVar17;
        }
        psVar9 = local_48 + 1;
        iVar5 = local_1b0 + 1;
      }
      bytes::bytes___Buffer__WriteByte(local_10);
      goto LAB_0056caef;
    }
  }
  peVar4 = runtime::runtime_newobject(&errors::errors_errorString___Struct_type.Type);
  (peVar4->s).len = 0x15;
  (peVar4->s).str =
       "invalid license valuetrailing license datalicense lease expiredinvalid host identitypeer identity missingKCP frame exceeds MTUobserved_peak_packetsconfigure TUN: %s: %wblock device requiredread-only file systempackage not installedlink has been severedstate not recoverabletrace/breakpoint trapuser defined signal 1user defined signal 2virtual timer expired/proc/self/setgroups"
  ;
  auVar16._8_8_ = peVar4;
  auVar16._0_8_ = &errors::_errors_errorString__implements__error__itab;
  return auVar16;
}

