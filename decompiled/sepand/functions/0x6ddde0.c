// rea decompile_all
// name: main.(*Router).recordDropsLocked
// address: 0x6ddde0
// body: available
// range: 0x6ddde0-0x6de2a4 inclusive
// non_contiguous: false
// provider: Ghidra 12.2 (ghidra)
// analysis_profile: 8de6b46d1f2a34184bf517fcde9890fb047072c2755489493353ae0a500eecee
// limitations: The session serves operations only after Ghidra reports default auto-analysis complete; incomplete analysis does not expose partial results.; Ghidra Program checkpoint mode is disabled: closing discards metadata edits; original executable bytes are unchanged. For stock ELF/PE/Mach-O on Linux/macOS, set REA_GHIDRA_CHECKPOINT_DIR to a private absolute directory before starting REA (restart MCP after changing its startup environment).; Cancelling an active Ghidra read request stops only that request when Ghidra answers it within 2000 ms, as a decompilation does (REA_GHIDRA_CANCEL_GRACE_MS, default). Cancelling an active edit (annotate_native_function, define_native_data_types, set_address_name, set_addresses_names), or a read Ghidra does not answer in time, terminates the ephemeral database and discards session annotations; the selected target remains open and the next provider query imports the original artifact again.; Default-space addresses use lowercase 0x-prefixed hexadecimal; other address spaces use <percent-encoded-space>:0x<hex>.; Known provider defect ghidra-9996 (jump-table-flow-references-omitted): Ghidra 12.2 can omit jump-table flow references and emit incorrect decompiler output for clang -O0 x86-64 switches whose case labels start above zero. Upstream issue https://github.com/NationalSecurityAgency/ghidra/issues/9996 is closed by c93917a622211349998f641de54cfdbe0e0e5bee, milestone 12.2.1, which is not yet released. This limitation is recorded for parsed 12.2 releases whose patch is below 12.2.1, including a zero patch and a suffix, and clears on 12.2.1. REA's verified switch lane compiles with -O2 and does not cover this shape.; Pseudocode is Ghidra decompiler output, not original source and not text-equivalent to Hopper output.; External functions and functions without an analyzable body return null; other decompiler failures remain explicit.
// pseudocode: provider-specific; not original source


void main___Router__recordDropsLocked(main_Router *r,int lane,uint64 before [3])

{
  int *piVar1;
  map_string_uint64 m;
  internal_runtime_maps_Map *piVar2;
  undefined8 *extraout_RAX;
  undefined8 *extraout_RAX_00;
  int *extraout_RAX_01;
  uint ~r0;
  int extraout_RAX_02;
  uint uVar3;
  undefined8 extraout_RAX_03;
  main_Router *extraout_RAX_04;
  undefined8 extraout_RCX;
  undefined8 uVar4;
  undefined8 extraout_RCX_00;
  int iVar5;
  int iVar6;
  int extraout_RBX;
  int extraout_RBX_00;
  undefined1 *unaff_RBP;
  undefined1 *puVar7;
  undefined8 *puVar8;
  undefined8 *extraout_R9;
  int iVar9;
  int extraout_R10;
  uint uVar10;
  undefined8 *extraout_R11;
  int unaff_R14;
  undefined8 in_XMM15_Qa;
  undefined8 in_XMM15_Qb;
  uint64 after [3];
  
  do {
                    /* Unresolved local var: main.dropEvent event@[???] */
    puVar7 = unaff_RBP;
    if (*(undefined1 **)(unaff_R14 + 0x10) < (undefined1 *)((int)register0x00000020 + -0x88)) {
      puVar7 = (undefined1 *)((int)register0x00000020 + -8);
      *(undefined1 **)((int)register0x00000020 + -8) = unaff_RBP;
      *(main_Router **)((int)register0x00000020 + 0x20) = r;
      *(int *)((int)register0x00000020 + 0x28) = lane;
      *(undefined8 *)((int)register0x00000020 + -0xd8) = in_XMM15_Qa;
      *(undefined8 *)((int)register0x00000020 + -0xd0) = in_XMM15_Qb;
      *(undefined8 *)((int)register0x00000020 + -0xd0) = in_XMM15_Qa;
      *(undefined8 *)((int)register0x00000020 + -200) = in_XMM15_Qb;
      m = r->queue->drops;
      *(undefined8 *)((int)register0x00000020 + -0x110) = 0x6dde3e;
      runtime_mapaccess1_faststr
                ((internal_abi_MapType *)&DAT_00a6b890,(internal_runtime_maps_Map *)m,
                 *(string *)((int)register0x00000020 + -0x108),&DAT_0075bd6b);
      *(undefined8 *)((int)register0x00000020 + -0xd8) = *extraout_RAX;
      piVar2 = *(internal_runtime_maps_Map **)
                (*(int *)(*(int *)((int)register0x00000020 + 0x20) + 0x48) + 0x1e0);
      *(undefined8 *)((int)register0x00000020 + -0x110) = 0x6dde71;
      runtime_mapaccess1_faststr
                ((internal_abi_MapType *)&DAT_00a6b890,piVar2,
                 *(string *)((int)register0x00000020 + -0x108),&DAT_0075b0c5);
      *(undefined8 *)((int)register0x00000020 + -0xd0) = *extraout_RAX_00;
      piVar2 = *(internal_runtime_maps_Map **)
                (*(int *)(*(int *)((int)register0x00000020 + 0x20) + 0x48) + 0x1e0);
      *(undefined8 *)((int)register0x00000020 + -0x110) = 0x6ddea5;
      runtime_mapaccess1_faststr
                ((internal_abi_MapType *)&DAT_00a6b890,piVar2,
                 *(string *)((int)register0x00000020 + -0x108),
                 "flowsbulk_writeflushbulk0bulk1<nil>MarchAprilmonthLocalfalsevaluefloat  -%sErrorlinuxfileshttpsimap2imap3imapspop3shostsclose&amp;&#34;&#39;RangeHTTP1HTTP2HTTP3%s %qAllowFoundchmodlstatcount (at defersweeptestRtestWexecWhchanexecRschedsudogtimergscanmheaptracepanicsleepslicegcing MB,  got= ...\n objs max=scav  ptr ] = (trap:init  ms, fault and  tab= tag= top=[...], fp:tls: SSLv3Early via arrayGreekint16int32int64uint8Slotssse41sse42ssse31562578125ClassparseRealmutf-8%s*%d:pathSHA-1P-224P-256P-384P-521ECDSA%s@%s, \n\r\tBUG:  from into with,\\\'\"`rangebad nconfigtun-fd%d:%d;SundayMondayFridayAugustminutesecondtime: GOROOTstring\n    \tStringFormat[]bytenetdnsdomaingophertelnetlisten.onionip+netsocketspliceacceptunusedactiveclosedCookiePragmaExpect</a>.\nLockedreadatTMPDIRrenameremovehangupkilledallow"
                );
      iVar5 = *extraout_RAX_01;
      *(int *)((int)register0x00000020 + -200) = iVar5;
      *(undefined8 *)((int)register0x00000020 + -0x40) =
           *(undefined8 *)((int)register0x00000020 + -0xd8);
      *(undefined8 *)((int)register0x00000020 + -0x38) =
           *(undefined8 *)((int)register0x00000020 + -0xd0);
      *(undefined8 *)((int)register0x00000020 + -0x38) =
           *(undefined8 *)((int)register0x00000020 + -0xd0);
      *(undefined8 *)((int)register0x00000020 + -0x30) =
           *(undefined8 *)((int)register0x00000020 + -200);
      if (((*(int *)((int)register0x00000020 + 8) == *(int *)((int)register0x00000020 + -0xd8)) &&
          (*(int *)((int)register0x00000020 + 0x10) == *(int *)((int)register0x00000020 + -0xd0)))
         && (*(int *)((int)register0x00000020 + 0x18) == iVar5)) {
        return;
      }
      *(undefined8 *)((int)register0x00000020 + -0x110) = 0x6ddf0c;
      time_Now(*(time_Time *)((int)register0x00000020 + -0x108));
      if ((int)~r0 < 0) {
        iVar5 = ((~r0 & 0x7fffffffffffffff) >> 0x1e) + 0xdd7b17f80;
      }
      else {
        iVar5 = extraout_RBX;
      }
      iVar9 = (int)(sdword)((dword)~r0 & 0x3fffffff);
      if ((int)~r0 < 0) {
        iVar6 = ((~r0 & 0x7fffffffffffffff) >> 0x1e) + 0xdd7b17f80;
      }
      else {
        iVar6 = extraout_RBX;
      }
      *(undefined8 *)((int)register0x00000020 + -0x80) = in_XMM15_Qa;
      *(undefined8 *)((int)register0x00000020 + -0x78) = in_XMM15_Qb;
      *(undefined8 *)((int)register0x00000020 + -0x70) = in_XMM15_Qa;
      *(undefined8 *)((int)register0x00000020 + -0x68) = in_XMM15_Qb;
      *(undefined8 *)((int)register0x00000020 + -0x60) = in_XMM15_Qa;
      *(undefined8 *)((int)register0x00000020 + -0x58) = in_XMM15_Qb;
      *(undefined8 *)((int)register0x00000020 + -0x50) = in_XMM15_Qa;
      *(undefined8 *)((int)register0x00000020 + -0x48) = in_XMM15_Qb;
      *(double *)((int)register0x00000020 + -0x80) =
           (double)(iVar5 * 1000000000 + iVar9 + -0x5e4dfc14c2e60000) / 1000000000.0;
      *(double *)((int)register0x00000020 + -0x78) =
           (double)(iVar6 * 1000000000 + iVar9 + -0x5e4dfc14c2e60000) / 1000000000.0;
      *(int *)((int)register0x00000020 + -0x70) = *(int *)((int)register0x00000020 + 0x28);
      *(int *)((int)register0x00000020 + -0x68) =
           *(int *)((int)register0x00000020 + -0x40) - *(int *)((int)register0x00000020 + 8);
      *(int *)((int)register0x00000020 + -0x60) =
           *(int *)((int)register0x00000020 + -0x38) - *(int *)((int)register0x00000020 + 0x10);
      *(int *)((int)register0x00000020 + -0x58) =
           *(int *)((int)register0x00000020 + -0x30) - *(int *)((int)register0x00000020 + 0x18);
      iVar5 = *(int *)((int)register0x00000020 + 0x20);
      uVar4 = *(undefined8 *)(*(int *)(iVar5 + 0x48) + 0x1a8);
      *(undefined8 *)((int)register0x00000020 + -0x50) =
           *(undefined8 *)(*(int *)(iVar5 + 0x48) + 0x1a0);
      *(undefined8 *)((int)register0x00000020 + -0x48) = uVar4;
      uVar3 = ~r0;
      uVar4 = extraout_RCX;
      iVar9 = extraout_RBX;
      if (*(int *)(iVar5 + 0x21b8) < 1) {
LAB_006de173:
        puVar8 = (undefined8 *)((int)register0x00000020 + -0x80);
        *(uint *)(iVar5 + 0x21c0) = uVar3;
        *(int *)(iVar5 + 0x21c8) = iVar9;
        if (runtime_writeBarrier._0_4_ != 0) {
          *(undefined8 *)((int)register0x00000020 + -0x110) = 0x6de196;
          runtime_gcWriteBarrier2();
          *extraout_R11 = extraout_RCX_00;
          extraout_R11[1] = extraout_RAX_03;
          uVar4 = extraout_RCX_00;
          puVar8 = extraout_R9;
          iVar5 = extraout_R10;
        }
        *(undefined8 *)(iVar5 + 0x21d0) = uVar4;
        uVar4 = puVar8[1];
        *(undefined8 *)((int)register0x00000020 + -0xc0) = *puVar8;
        *(undefined8 *)((int)register0x00000020 + -0xb8) = uVar4;
        uVar4 = puVar8[3];
        *(undefined8 *)((int)register0x00000020 + -0xb0) = puVar8[2];
        *(undefined8 *)((int)register0x00000020 + -0xa8) = uVar4;
        uVar4 = puVar8[5];
        *(undefined8 *)((int)register0x00000020 + -0xa0) = puVar8[4];
        *(undefined8 *)((int)register0x00000020 + -0x98) = uVar4;
        uVar4 = puVar8[7];
        *(undefined8 *)((int)register0x00000020 + -0x90) = puVar8[6];
        *(undefined8 *)((int)register0x00000020 + -0x88) = uVar4;
        if (*(uint *)(iVar5 + 0x21b0) < 0x20) {
          iVar9 = iVar5 + *(uint *)(iVar5 + 0x21b0) * 0x40;
          uVar4 = *(undefined8 *)((int)register0x00000020 + -0xb8);
          *(undefined8 *)(iVar9 + 0x19b0) = *(undefined8 *)((int)register0x00000020 + -0xc0);
          *(undefined8 *)(iVar9 + 0x19b8) = uVar4;
          uVar4 = *(undefined8 *)((int)register0x00000020 + -0xa8);
          *(undefined8 *)(iVar9 + 0x19c0) = *(undefined8 *)((int)register0x00000020 + -0xb0);
          *(undefined8 *)(iVar9 + 0x19c8) = uVar4;
          uVar4 = *(undefined8 *)((int)register0x00000020 + -0x98);
          *(undefined8 *)(iVar9 + 0x19d0) = *(undefined8 *)((int)register0x00000020 + -0xa0);
          *(undefined8 *)(iVar9 + 0x19d8) = uVar4;
          uVar4 = *(undefined8 *)((int)register0x00000020 + -0x88);
          *(undefined8 *)(iVar9 + 0x19e0) = *(undefined8 *)((int)register0x00000020 + -0x90);
          *(undefined8 *)(iVar9 + 0x19e8) = uVar4;
          iVar9 = *(int *)(iVar5 + 0x21b0);
          *(uint *)(iVar5 + 0x21b0) =
               (iVar9 - (iVar9 + ((uint)(iVar9 + 1 >> 0x3f) >> 0x3b) + 1 & 0xffffffffffffffe0)) + 1;
          iVar9 = *(int *)(iVar5 + 0x21b8) + 1;
          if (0x20 < iVar9) {
            iVar9 = 0x20;
          }
          *(int *)(iVar5 + 0x21b8) = iVar9;
          return;
        }
        *(undefined8 *)((int)register0x00000020 + -0x110) = 0x6de27c;
        runtime_panicBounds();
      }
      else {
        iVar6 = *(int *)(iVar5 + 0x21b0);
        uVar10 = (iVar6 - (iVar6 + ((uint)(iVar6 + 0x1f >> 0x3f) >> 0x3b) + 0x1f &
                          0xffffffffffffffe0)) + 0x1f;
        if (uVar10 < 0x20) {
          iVar6 = uVar10 * 0x40;
          if (*(int *)(iVar5 + 0x19c0 + iVar6) == *(int *)((int)register0x00000020 + 0x28)) {
            *(int *)((int)register0x00000020 + -0x18) = extraout_RBX;
            *(undefined8 *)((int)register0x00000020 + -0x10) = extraout_RCX;
            *(uint *)((int)register0x00000020 + -0x20) = ~r0;
            *(int *)((int)register0x00000020 + -0x28) = iVar6;
            *(undefined8 *)((int)register0x00000020 + -0x110) = 0x6de0ce;
            time_Time_Sub(*(time_Time *)((int)register0x00000020 + -0x108),
                          *(time_Time *)((int)register0x00000020 + -0xf0),~r0);
            if (extraout_RAX_02 < 20000000) {
              iVar5 = *(int *)((int)register0x00000020 + -0x28);
              iVar9 = *(int *)((int)register0x00000020 + 0x20);
              *(undefined8 *)(iVar9 + 0x19b8 + iVar5) =
                   *(undefined8 *)((int)register0x00000020 + -0x78);
              piVar1 = (int *)(iVar9 + 0x19c8 + iVar5);
              *piVar1 = *piVar1 + *(int *)((int)register0x00000020 + -0x68);
              piVar1 = (int *)(iVar9 + 0x19d0 + iVar5);
              *piVar1 = *piVar1 + *(int *)((int)register0x00000020 + -0x60);
              piVar1 = (int *)(iVar9 + 0x19d8 + iVar5);
              *piVar1 = *piVar1 + *(int *)((int)register0x00000020 + -0x58);
              uVar4 = *(undefined8 *)((int)register0x00000020 + -0x48);
              *(undefined8 *)(iVar9 + iVar5 + 0x19e0) =
                   *(undefined8 *)((int)register0x00000020 + -0x50);
              *(undefined8 *)(iVar9 + iVar5 + 0x19e8) = uVar4;
              return;
            }
            uVar3 = *(uint *)((int)register0x00000020 + -0x20);
            uVar4 = *(undefined8 *)((int)register0x00000020 + -0x10);
            iVar9 = *(int *)((int)register0x00000020 + -0x18);
            iVar5 = *(int *)((int)register0x00000020 + 0x20);
          }
          goto LAB_006de173;
        }
      }
      *(undefined8 *)((int)register0x00000020 + -0x110) = 0x6de286;
      runtime_panicBounds();
      register0x00000020 = (BADSPACEBASE *)((int)register0x00000020 + -0x108);
      r = extraout_RAX_04;
      lane = extraout_RBX_00;
    }
    *(main_Router **)((int)register0x00000020 + 0x20) = r;
    *(int *)((int)register0x00000020 + 0x28) = lane;
    *(undefined8 *)((int)register0x00000020 + -8) = 0x6de296;
    runtime_morestack_noctxt();
    r = *(main_Router **)((int)register0x00000020 + 0x20);
    lane = *(int *)((int)register0x00000020 + 0x28);
    unaff_RBP = puVar7;
  } while( true );
}

