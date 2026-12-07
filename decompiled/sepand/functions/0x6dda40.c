// rea decompile_all
// name: main.(*Router).finishSendLocked
// address: 0x6dda40
// body: available
// range: 0x6dda40-0x6ddddb inclusive
// non_contiguous: false
// provider: Ghidra 12.2 (ghidra)
// analysis_profile: 8de6b46d1f2a34184bf517fcde9890fb047072c2755489493353ae0a500eecee
// limitations: The session serves operations only after Ghidra reports default auto-analysis complete; incomplete analysis does not expose partial results.; Ghidra Program checkpoint mode is disabled: closing discards metadata edits; original executable bytes are unchanged. For stock ELF/PE/Mach-O on Linux/macOS, set REA_GHIDRA_CHECKPOINT_DIR to a private absolute directory before starting REA (restart MCP after changing its startup environment).; Cancelling an active Ghidra read request stops only that request when Ghidra answers it within 2000 ms, as a decompilation does (REA_GHIDRA_CANCEL_GRACE_MS, default). Cancelling an active edit (annotate_native_function, define_native_data_types, set_address_name, set_addresses_names), or a read Ghidra does not answer in time, terminates the ephemeral database and discards session annotations; the selected target remains open and the next provider query imports the original artifact again.; Default-space addresses use lowercase 0x-prefixed hexadecimal; other address spaces use <percent-encoded-space>:0x<hex>.; Known provider defect ghidra-9996 (jump-table-flow-references-omitted): Ghidra 12.2 can omit jump-table flow references and emit incorrect decompiler output for clang -O0 x86-64 switches whose case labels start above zero. Upstream issue https://github.com/NationalSecurityAgency/ghidra/issues/9996 is closed by c93917a622211349998f641de54cfdbe0e0e5bee, milestone 12.2.1, which is not yet released. This limitation is recorded for parsed 12.2 releases whose patch is below 12.2.1, including a zero patch and a suffix, and clears on 12.2.1. REA's verified switch lane compiles with -O2 and does not cover this shape.; Pseudocode is Ghidra decompiler output, not original source and not text-equivalent to Hopper output.; External functions and functions without an analyzable body return null; other decompiler failures remain explicit.
// pseudocode: provider-specific; not original source


void main___Router__finishSendLocked
               (main_Router *r,int lane,int size,int written,time_Duration writeTime,
               time_Duration flushTime,bool failed,time_Time now)

{
  uint64 *puVar1;
  uint uVar2;
  double dVar3;
  float64 fVar4;
  undefined8 uVar5;
  main_Router *extraout_RAX;
  main_Router *extraout_RAX_00;
  int extraout_RCX;
  main_sendEvent *pmVar6;
  int extraout_RCX_00;
  float64 *extraout_RBX;
  float64 *pfVar7;
  uint extraout_RBX_00;
  undefined1 *puVar8;
  undefined1 *unaff_RBP;
  undefined1 *puVar9;
  int iVar10;
  int extraout_RSI;
  int extraout_RSI_00;
  undefined8 extraout_RDI;
  int extraout_RDI_00;
  int extraout_R8;
  char extraout_R9B;
  char extraout_R9B_00;
  undefined8 *extraout_R11;
  int unaff_R14;
  double dVar11;
  double dVar12;
  double dVar13;
  double dVar14;
  float64 in_XMM15_Qa;
  int in_XMM15_Qb;
  
  do {
                    /* Unresolved local var: float64 f@[???]
                       Unresolved local var: int bucket@[???]
                       Unresolved local var: float64 w@[???] */
    puVar8 = (undefined1 *)register0x00000020;
    puVar9 = unaff_RBP;
    if (*(undefined1 **)(unaff_R14 + 0x10) < register0x00000020) {
      puVar9 = (undefined1 *)((int)register0x00000020 + -8);
      *(undefined1 **)((int)register0x00000020 + -8) = unaff_RBP;
      if ((uint)lane < 3) {
        if (size < written) {
          written = size;
        }
        iVar10 = 0;
        if (0 < written) {
          iVar10 = written;
        }
        r->sendStats[lane].Bytes = r->sendStats[lane].Bytes + iVar10;
        puVar1 = &r->sendStats[lane].Batches;
        *puVar1 = *puVar1 + 1;
        if (size < 0x801) {
          iVar10 = 0;
        }
        else if (size < 0x2001) {
          iVar10 = 1;
        }
        else if (size < 0x4001) {
          iVar10 = 2;
        }
        else {
          iVar10 = 3;
        }
        puVar1 = r->sendStats[lane].BatchSizeBuckets + iVar10;
        *puVar1 = *puVar1 + 1;
        if (failed != false) {
          puVar1 = &r->sendStats[lane].Errors;
          *puVar1 = *puVar1 + 1;
        }
        dVar11 = (double)writeTime / 1000000.0;
        dVar3 = (double)flushTime / 1000000.0;
        r->sendStats[lane].WriteTotalMS =
             (float64)((double)r->sendStats[lane].WriteTotalMS + dVar11);
        r->sendStats[lane].FlushTotalMS = (float64)((double)r->sendStats[lane].FlushTotalMS + dVar3)
        ;
        dVar12 = -(double)r->sendStats[lane].WriteMaxMS;
        dVar13 = dVar12;
        if (-dVar11 <= dVar12) {
          dVar13 = -dVar11;
        }
        dVar14 = dVar13;
        if (dVar12 <= dVar13) {
          dVar14 = dVar12;
        }
        r->sendStats[lane].WriteMaxMS = (float64)-(double)((uint)dVar14 | (uint)dVar13);
        dVar12 = -(double)r->sendStats[lane].FlushMaxMS;
        dVar13 = dVar12;
        if (-dVar3 <= dVar12) {
          dVar13 = -dVar3;
        }
        dVar14 = dVar13;
        if (dVar12 <= dVar13) {
          dVar14 = dVar12;
        }
        r->sendStats[lane].FlushMaxMS = (float64)-(double)((uint)dVar14 | (uint)dVar13);
        dVar12 = -(double)r->sendStats[lane].TotalMaxMS;
        dVar13 = dVar12;
        if (-(dVar11 + dVar3) <= dVar12) {
          dVar13 = -(dVar11 + dVar3);
        }
        dVar14 = dVar13;
        if (dVar12 <= dVar13) {
          dVar14 = dVar12;
        }
        r->sendStats[lane].TotalMaxMS = (float64)-(double)((uint)dVar14 | (uint)dVar13);
        r->sendStats[lane].PendingPhase.len = 4;
        pfVar7 = &r->sendStats[lane].PendingSinceUnix;
        iVar10 = writeTime + flushTime;
        if (runtime_writeBarrier._0_4_ != 0) {
          *(double *)((int)register0x00000020 + -0x10) = dVar11;
          *(double *)((int)register0x00000020 + -0x18) = dVar3;
          *(undefined8 *)((int)register0x00000020 + -0x58) = 0x6ddc0d;
          runtime_gcWriteBarrier1();
          *extraout_R11 = extraout_RDI;
          dVar3 = *(double *)((int)register0x00000020 + -0x18);
          dVar11 = *(double *)((int)register0x00000020 + -0x10);
          r = extraout_RAX;
          size = extraout_RCX;
          pfVar7 = extraout_RBX;
          iVar10 = extraout_RSI;
          failed = (bool)extraout_R9B;
        }
        r->sendStats[lane].PendingPhase.str = (uint8 *)0x75b219;
        *pfVar7 = in_XMM15_Qa;
        pfVar7[1] = (float64)in_XMM15_Qb;
        if (iVar10 < 20000000) {
          return;
        }
        uVar2 = *(uint *)((int)register0x00000020 + 8);
        if ((int)uVar2 < 0) {
          iVar10 = ((uVar2 & 0x7fffffffffffffff) >> 0x1e) + 0xdd7b17f80;
        }
        else {
          iVar10 = *(int *)((int)register0x00000020 + 0x10);
        }
        *(float64 *)((int)register0x00000020 + -0x50) = in_XMM15_Qa;
        *(int *)((int)register0x00000020 + -0x48) = in_XMM15_Qb;
        *(float64 *)((int)register0x00000020 + -0x40) = in_XMM15_Qa;
        *(int *)((int)register0x00000020 + -0x38) = in_XMM15_Qb;
        *(float64 *)((int)register0x00000020 + -0x30) = in_XMM15_Qa;
        *(int *)((int)register0x00000020 + -0x28) = in_XMM15_Qb;
        *(float64 *)((int)register0x00000020 + -0x28) = in_XMM15_Qa;
        *(int *)((int)register0x00000020 + -0x20) = in_XMM15_Qb;
        *(double *)((int)register0x00000020 + -0x50) =
             (double)((int)(sdword)((dword)uVar2 & 0x3fffffff) + iVar10 * 1000000000 +
                     -0x5e4dfc14c2e60000) / 1000000000.0;
        *(double *)((int)register0x00000020 + -0x48) = dVar11;
        *(double *)((int)register0x00000020 + -0x40) = dVar3;
        *(int *)((int)register0x00000020 + -0x38) = size;
        iVar10 = r->queue->bytes[1];
        *(int *)((int)register0x00000020 + -0x30) = r->queue->bytes[0];
        *(int *)((int)register0x00000020 + -0x28) = iVar10;
        *(bool *)((int)register0x00000020 + -0x20) = failed;
        uVar2 = r->sendStats[lane].ring.next;
        if (uVar2 < 0x20) {
          pmVar6 = r->sendStats[lane].ring.items + uVar2;
          fVar4 = *(float64 *)((int)register0x00000020 + -0x48);
          pmVar6->Unix = *(float64 *)((int)register0x00000020 + -0x50);
          pmVar6->WriteMS = fVar4;
          iVar10 = *(int *)((int)register0x00000020 + -0x38);
          pmVar6->FlushMS = *(float64 *)((int)register0x00000020 + -0x40);
          pmVar6->Bytes = iVar10;
          iVar10 = *(int *)((int)register0x00000020 + -0x28);
          pmVar6->QueueBytes[0] = *(int *)((int)register0x00000020 + -0x30);
          pmVar6->QueueBytes[1] = iVar10;
          uVar5 = *(undefined8 *)((int)register0x00000020 + -0x20);
          pmVar6->QueueBytes[1] = *(int *)((int)register0x00000020 + -0x28);
          *(undefined8 *)&pmVar6->Error = uVar5;
          iVar10 = r->sendStats[lane].ring.next;
          r->sendStats[lane].ring.next =
               (iVar10 - (iVar10 + ((uint)(iVar10 + 1 >> 0x3f) >> 0x3b) + 1 & 0xffffffffffffffe0)) +
               1;
          iVar10 = r->sendStats[lane].ring.count + 1;
          if (0x20 < iVar10) {
            iVar10 = 0x20;
          }
          r->sendStats[lane].ring.count = iVar10;
          return;
        }
        *(undefined8 *)((int)register0x00000020 + -0x58) = 0x6ddd85;
        runtime_panicBounds();
      }
      puVar8 = (undefined1 *)((int)register0x00000020 + -0x50);
      *(undefined8 *)((int)register0x00000020 + -0x58) = 0x6ddd8a;
      runtime_panicBounds();
      r = extraout_RAX_00;
      size = extraout_RCX_00;
      lane = extraout_RBX_00;
      writeTime = extraout_RSI_00;
      written = extraout_RDI_00;
      flushTime = extraout_R8;
      failed = (bool)extraout_R9B_00;
    }
    *(main_Router **)(puVar8 + 0x20) = r;
    *(int *)(puVar8 + 0x28) = lane;
    *(int *)(puVar8 + 0x30) = size;
    *(int *)(puVar8 + 0x38) = written;
    *(time_Duration *)(puVar8 + 0x40) = writeTime;
    *(time_Duration *)(puVar8 + 0x48) = flushTime;
    puVar8[0x50] = failed;
    *(undefined8 *)(puVar8 + -8) = 0x6dddb3;
    runtime_morestack_noctxt();
    r = *(main_Router **)(puVar8 + 0x20);
    lane = *(int *)(puVar8 + 0x28);
    size = *(int *)(puVar8 + 0x30);
    written = *(int *)(puVar8 + 0x38);
    writeTime = *(time_Duration *)(puVar8 + 0x40);
    flushTime = *(time_Duration *)(puVar8 + 0x48);
    failed = (bool)puVar8[0x50];
    register0x00000020 = (BADSPACEBASE *)puVar8;
    unaff_RBP = puVar9;
  } while( true );
}

