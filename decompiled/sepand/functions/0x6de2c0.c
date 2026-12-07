// rea decompile_all
// name: main.(*Router).sendStatusSnapshotLocked
// address: 0x6de2c0
// body: available
// range: 0x6de2c0-0x6de519 inclusive
// non_contiguous: false
// provider: Ghidra 12.2 (ghidra)
// analysis_profile: 8de6b46d1f2a34184bf517fcde9890fb047072c2755489493353ae0a500eecee
// limitations: The session serves operations only after Ghidra reports default auto-analysis complete; incomplete analysis does not expose partial results.; Ghidra Program checkpoint mode is disabled: closing discards metadata edits; original executable bytes are unchanged. For stock ELF/PE/Mach-O on Linux/macOS, set REA_GHIDRA_CHECKPOINT_DIR to a private absolute directory before starting REA (restart MCP after changing its startup environment).; Cancelling an active Ghidra read request stops only that request when Ghidra answers it within 2000 ms, as a decompilation does (REA_GHIDRA_CANCEL_GRACE_MS, default). Cancelling an active edit (annotate_native_function, define_native_data_types, set_address_name, set_addresses_names), or a read Ghidra does not answer in time, terminates the ephemeral database and discards session annotations; the selected target remains open and the next provider query imports the original artifact again.; Default-space addresses use lowercase 0x-prefixed hexadecimal; other address spaces use <percent-encoded-space>:0x<hex>.; Known provider defect ghidra-9996 (jump-table-flow-references-omitted): Ghidra 12.2 can omit jump-table flow references and emit incorrect decompiler output for clang -O0 x86-64 switches whose case labels start above zero. Upstream issue https://github.com/NationalSecurityAgency/ghidra/issues/9996 is closed by c93917a622211349998f641de54cfdbe0e0e5bee, milestone 12.2.1, which is not yet released. This limitation is recorded for parsed 12.2 releases whose patch is below 12.2.1, including a zero patch and a suffix, and clears on 12.2.1. REA's verified switch lane compiles with -O2 and does not cover this shape.; Pseudocode is Ghidra decompiler output, not original source and not text-equivalent to Hopper output.; External functions and functions without an analyzable body return null; other decompiler failures remain explicit.
// pseudocode: provider-specific; not original source


void main___Router__sendStatusSnapshotLocked(main_Router *r,interface___ ~r0)

{
  undefined8 uVar1;
  int extraout_RAX;
  main_Router *extraout_RAX_00;
  int iVar2;
  undefined1 *puVar3;
  undefined1 *unaff_RBP;
  undefined1 *puVar4;
  main_sendTelemetry *pmVar5;
  uint64 *~r0_00;
  undefined8 *puVar6;
  int iVar7;
  undefined8 *puVar8;
  int iVar9;
  int iVar10;
  int unaff_R14;
  byte bVar11;
  
                    /* Unresolved local var: main.sendTelemetry[3] result@[???] */
  bVar11 = 0;
  while ((puVar3 = (undefined1 *)register0x00000020, puVar4 = unaff_RBP,
         register0x00000020 < (undefined1 *)0x3cf0 ||
         ((undefined1 *)((int)register0x00000020 + -0x3cf0) <= *(undefined1 **)(unaff_R14 + 0x10))))
  {
LAB_006de506:
    *(main_Router **)(puVar3 + 8) = r;
    *(undefined8 *)(puVar3 + -8) = 0x6de510;
    runtime_morestack_noctxt();
    r = *(main_Router **)(puVar3 + 8);
    register0x00000020 = (BADSPACEBASE *)puVar3;
    unaff_RBP = puVar4;
  }
  puVar4 = (undefined1 *)((int)register0x00000020 + -8);
  *(undefined1 **)((int)register0x00000020 + -8) = unaff_RBP;
  puVar3 = (undefined1 *)((int)register0x00000020 + -0x3d70);
                    /* Unresolved local var: main.sendTelemetry[3] result@[???]
                       Unresolved local var: int lane@[???] */
  *(main_Router **)((int)register0x00000020 + 8) = r;
  pmVar5 = r->sendStats;
  ~r0_00 = (uint64 *)((int)register0x00000020 + -0x3d48);
  for (iVar2 = 0x2df; iVar2 != 0; iVar2 = iVar2 + -1) {
    *~r0_00 = pmVar5->Bytes;
    pmVar5 = (main_sendTelemetry *)((int)pmVar5 + (uint)bVar11 * -0x10 + 8);
    ~r0_00 = ~r0_00 + (uint)bVar11 * -2 + 1;
  }
  iVar2 = 0;
  do {
    if (2 < iVar2) {
      puVar8 = (undefined8 *)((int)register0x00000020 + -0x3d48);
      puVar6 = (undefined8 *)((int)register0x00000020 + -0x2650);
      for (iVar2 = 0x2df; iVar2 != 0; iVar2 = iVar2 + -1) {
        *puVar6 = *puVar8;
        puVar8 = puVar8 + (uint)bVar11 * -2 + 1;
        puVar6 = puVar6 + (uint)bVar11 * -2 + 1;
      }
      if (r->bulkCarriers != 1) {
        *(undefined8 *)((int)register0x00000020 + -0x3d78) = 0x6de4e5;
        runtime_convT((internal_abi_Type *)&DAT_00a5f238,
                      (undefined1 *)((int)register0x00000020 + -0x2650),(void *)0x0);
        return;
      }
      puVar8 = (undefined8 *)((int)register0x00000020 + -0xf58);
      for (iVar2 = 0x1ea; iVar2 != 0; iVar2 = iVar2 + -1) {
        *puVar8 = 0;
        puVar8 = puVar8 + (uint)bVar11 * -2 + 1;
      }
      puVar8 = (undefined8 *)((int)register0x00000020 + -0x2650);
      puVar6 = (undefined8 *)((int)register0x00000020 + -0xf58);
      for (iVar2 = 0xf5; iVar2 != 0; iVar2 = iVar2 + -1) {
        *puVar6 = *puVar8;
        puVar8 = puVar8 + (uint)bVar11 * -2 + 1;
        puVar6 = puVar6 + (uint)bVar11 * -2 + 1;
      }
      puVar8 = (undefined8 *)((int)register0x00000020 + -0x1ea8);
      puVar6 = (undefined8 *)((int)register0x00000020 + -0x7b0);
      for (iVar2 = 0xf5; iVar2 != 0; iVar2 = iVar2 + -1) {
        *puVar6 = *puVar8;
        puVar8 = puVar8 + (uint)bVar11 * -2 + 1;
        puVar6 = puVar6 + (uint)bVar11 * -2 + 1;
      }
      *(undefined8 *)((int)register0x00000020 + -0x3d78) = 0x6de4be;
      runtime_convT((internal_abi_Type *)&DAT_00a5e980,
                    (undefined1 *)((int)register0x00000020 + -0xf58),(void *)0x0);
      return;
    }
    *(int *)((int)register0x00000020 + -0x3d58) = iVar2;
    *(int *)((int)register0x00000020 + -0x3d50) = iVar2 * 0x7a8;
    iVar2 = r->sendStats[iVar2].ring.count;
    *(undefined8 *)((int)register0x00000020 + -0x3d78) = 0x6de347;
    runtime_makeslice((internal_abi_Type *)&DAT_00abca88,iVar2,iVar2,~r0_00);
    r = *(main_Router **)((int)register0x00000020 + 8);
    iVar2 = *(int *)((int)register0x00000020 + -0x3d50);
    ~r0_00 = *(uint64 **)((int)(r->sendStats[0].ring.items + 0x20) + iVar2 + 8);
    for (iVar7 = 0; iVar7 < (int)~r0_00; iVar7 = iVar7 + 1) {
      iVar9 = *(int *)((int)(r->sendStats[0].ring.items + 0x20) + iVar2) -
              *(int *)((int)(r->sendStats[0].ring.items + 0x20) + iVar2 + 8);
      iVar10 = iVar7 + iVar9;
      iVar10 = iVar10 - (((uint)(iVar9 + iVar7 + 0x20 >> 0x3f) >> 0x3b) + iVar10 + 0x20 &
                        0xffffffffffffffe0);
      if (0x1f < iVar10 + 0x20U) {
        *(undefined8 *)((int)register0x00000020 + -0x3d78) = 0x6de505;
        runtime_panicBounds();
        r = extraout_RAX_00;
        goto LAB_006de506;
      }
      puVar8 = (undefined8 *)(iVar7 * 0x38 + extraout_RAX);
      iVar10 = iVar10 * 0x38 + iVar2 + 0x350;
      uVar1 = *(undefined8 *)((int)r + iVar10 + 0x708);
      *puVar8 = *(undefined8 *)((int)r + iVar10 + 0x700);
      puVar8[1] = uVar1;
      uVar1 = *(undefined8 *)((int)r + iVar10 + 0x718);
      puVar8[2] = *(undefined8 *)((int)r + iVar10 + 0x710);
      puVar8[3] = uVar1;
      uVar1 = *(undefined8 *)((int)r + iVar10 + 0x728);
      puVar8[4] = *(undefined8 *)((int)r + iVar10 + 0x720);
      puVar8[5] = uVar1;
      uVar1 = *(undefined8 *)((int)r + iVar10 + 0x730);
      puVar8[5] = *(undefined8 *)((int)r + iVar10 + 0x728);
      puVar8[6] = uVar1;
    }
    *(int *)((int)register0x00000020 + iVar2 + -0x3cc8) = extraout_RAX;
    *(uint64 **)((int)register0x00000020 + iVar2 + -0x3cc0) = ~r0_00;
    *(uint64 **)((int)register0x00000020 + iVar2 + -0x3cb8) = ~r0_00;
    if (*(int *)((int)register0x00000020 + iVar2 + -0x3ce0) == 0) {
      *(char **)((int)register0x00000020 + iVar2 + -0x3ce8) =
           "idleiranrolemodeJuneJuly as hour in /etctrueuintmap[icmpigmp \r\t\nftpshttppop3smtp) = dialreadfile on bindunixHost&lt;&gt;POSTHEAD1080Etag%x\r\nDateGone/tmpopenstatsynclinkheapquitallgallprootitabsbrkdead is LEAFbase at Has used of  <==GOGC] = s + ,r2= pc=: p=cas1cas2cas3cas4cas5cas6\n\tm= sp= sp: lr: fp= gp= mp=bad\n) m=boolAtoiint8chanfunccallElemCtrlkind != ermsfsrmsse3avx2bmi1bmi23125bitsNameTypeFromDATAPINGIdleOpen0x%xhostconndateX4_2xn--sha1AVX2nulljson_-.*etagfromvaryasn1,#=:cx16sse2tcp5:checkflowsbulk_writeflushbulk0bulk1<nil>MarchAprilmonthLocalfalsevaluefloat  -%sErrorlinuxfileshttpsimap2imap3imapspop3shostsclose&amp;&#34;&#39;RangeHTTP1HTTP2HTTP3%s %qAllowFoundchmodlstatcount (at defersweeptestRtestWexecWhchanexecRschedsudogtimergscanmheaptracepanicsleepslicegcing MB,  got= ...\n objs max=scav  ptr ] = (trap:init  ms, fault and  tab= tag= top=[...], fp:tls: SSLv3Early via arrayGreekint16int32int64uint8Slotssse41sse42ssse31562578125ClassparseRealmutf-8%s*%d:pathSHA-1P-224P-256P-384P-521ECDSA%s@%s, \n\r\tBUG:  from into with,\\\'\"`rangebad nconfigtun-fd%d:%d;SundayMondayFridayAugustminutesecondtime: GOROOTstring\n    \tStringFormat[]bytenetdnsdomaingophertelnetlisten.onionip+netsocketspliceacceptunusedactiveclosedCookiePragmaExpect</a>.\nLockedreadatTMPDIRrenameremovehangupkilledallow"
      ;
      *(undefined8 *)((int)register0x00000020 + iVar2 + -0x3ce0) = 4;
    }
    iVar2 = *(int *)((int)register0x00000020 + -0x3d58) + 1;
                    /* Unresolved local var:
                       []go.shape.struct_{_Unix_float64_"json:\"unix\"";_WriteMS_float64_"json:\"write_ms\"";_FlushMS_float64_"json:\"flush_ms\"";_Bytes_int_"json:\"bytes\"";_QueueBytes_[2]int_"json:\"queue_bytes\"";_Error_bool_"json:\"error\""_}
                       result@[???]
                       Unresolved local var: int i@[???] */
  } while( true );
}

